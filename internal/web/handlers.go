package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/vBerthe21/appGastos/internal/service"
	"github.com/vBerthe21/appGastos/internal/web/vistas"
)

// En el servidor ponemos PRODUCCION=1: ahí hay HTTPS y la cookie solo viaja cifrada.
var produccion = os.Getenv("PRODUCCION") == "1"

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// Argentina es UTC-3 todo el año (no tiene horario de verano), así que alcanza con una zona fija.
var zonaAR = time.FixedZone("ART", -3*60*60)

func hoy() time.Time {
	return time.Now().In(zonaAR)
}

// mensajeValidacion: "dato invalido: el monto tiene que ser mayor a 0" -> "El monto tiene que ser mayor a 0"
func mensajeValidacion(err error) string {
	msg := strings.TrimPrefix(err.Error(), service.ErrValidacion.Error()+": ")
	letra, tam := utf8.DecodeRuneInString(msg)
	return string(unicode.ToUpper(letra)) + msg[tam:]
}

func leerFormulario(r *http.Request) (service.NuevaTransaccion, error) {
	dni, err := strconv.ParseInt(r.FormValue("dni"), 10, 32)
	if err != nil {
		return service.NuevaTransaccion{}, errors.New("DNI inválido")
	}

	var idGrupo *int32
	if grupoTexto := r.FormValue("grupo"); grupoTexto != "" {
		grupo, err := strconv.ParseInt(grupoTexto, 10, 32)
		if err != nil {
			return service.NuevaTransaccion{}, errors.New("grupo inválido")
		}
		g := int32(grupo)
		idGrupo = &g
	}

	fecha, err := time.Parse("2006-01-02", r.FormValue("fecha"))
	if err != nil {
		return service.NuevaTransaccion{}, errors.New("fecha inválida, usar AAAA-MM-DD")
	}

	return service.NuevaTransaccion{
		DniUsuario:  int32(dni),
		IDGrupo:     idGrupo,
		Fecha:       fecha,
		Tipo:        r.FormValue("tipo"),
		Monto:       r.FormValue("monto"),
		Descripcion: r.FormValue("descripcion"),
	}, nil
}

func (h *Handler) Inicio(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r) // fijo hasta que haya login

	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el inicio", http.StatusInternalServerError)
		return
	}
	movs, err := h.svc.ListarPorUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el inicio", http.StatusInternalServerError)
		return
	}
	if len(movs) > 5 {
		movs = movs[:5]
	}
	vistas.Inicio(e, movs).Render(r.Context(), w)
}

func (h *Handler) Grupos(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los grupos", http.StatusInternalServerError)
		return
	}
	invitaciones, err := h.svc.InvitacionesPendientes(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los grupos", http.StatusInternalServerError)
		return
	}
	vistas.Grupos(grupos, invitaciones, len(grupos) == 0).Render(r.Context(), w)
}

// POST /grupos
func (h *Handler) CrearGrupo(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	nombre := r.FormValue("nombre")

	id, err := h.svc.CrearGrupo(r.Context(), dni, nombre)
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormNuevoGrupo(nombre, mensajeValidacion(err)).Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		vistas.FormNuevoGrupo(nombre, "No se pudo crear el grupo, probá de nuevo").Render(r.Context(), w)
		return
	}
	w.Header().Set("HX-Redirect", fmt.Sprintf("/grupos/%d", id))
}

func (h *Handler) GrupoDetalle(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	g, ok := h.grupoPropio(w, r, dni)
	if !ok {
		return
	}
	aportes, err := h.svc.ListarAportes(r.Context(), g.ID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return
	}
	movs, err := h.svc.ListarPorGrupo(r.Context(), g.ID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return
	}
	admin, err := h.svc.AdminDeGrupo(r.Context(), g.ID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return
	}
	vistas.GrupoDetalle(g, admin, dni, aportes, movs).Render(r.Context(), w)
}

func (h *Handler) Historial(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	tipo := strings.ToUpper(r.URL.Query().Get("tipo")) // "", "G" o "I"

	movs, err := h.svc.ListarPorUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el historial", http.StatusInternalServerError)
		return
	}

	if tipo == "G" || tipo == "I" {
		var filtrados []service.Transaccion
		for _, t := range movs {
			if t.Tipo == tipo {
				filtrados = append(filtrados, t)
			}
		}
		movs = filtrados
	} else {
		tipo = "" // cualquier otra cosa en la dirección cuenta como "Todos"
	}
	vistas.Historial(movs, tipo).Render(r.Context(), w)
}

func (h *Handler) Cargar(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el formulario", http.StatusInternalServerError)
		return
	}
	d := vistas.DatosForm{Tipo: "G", Fecha: hoy().Format("2006-01-02")}
	vistas.Cargar(grupos, d).Render(r.Context(), w)
}

func (h *Handler) Guardar(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al guardar", http.StatusInternalServerError)
		return
	}

	r.ParseForm()
	r.Form.Set("dni", strconv.Itoa(int(dni))) // el dni lo pone el servidor, nunca el navegador

	// Lo que escribió, para devolvérselo si algo falla
	d := datosDelForm(r)
	n, err := leerFormulario(r)
	if err != nil {
		vistas.FormCarga(grupos, d, "", "Revisá la fecha y el grupo").Render(r.Context(), w)
		return
	}
	_, err = h.svc.CrearTransaccion(r.Context(), n)
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormCarga(grupos, d, "", mensajeValidacion(err)).Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		vistas.FormCarga(grupos, d, "", "No se pudo guardar, probá de nuevo").Render(r.Context(), w)
		return
	}

	// Formulario limpio, pero conserva tipo, fecha y grupo para cargar varios seguidos
	limpio := vistas.DatosForm{Tipo: d.Tipo, Fecha: d.Fecha, Grupo: d.Grupo}
	vistas.FormCarga(grupos, limpio, "Guardado ✓", "").Render(r.Context(), w)
}

func (h *Handler) Ajustes(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los ajustes", http.StatusInternalServerError)
		return
	}
	vinculado, err := h.svc.TelegramVinculado(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	vistas.Ajustes(dni, e, vinculado).Render(r.Context(), w)
}

// movimientoPropio lee el id de la dirección y trae el movimiento, solo si es del usuario.
// Si algo falla, ya responde el error y devuelve ok = false.
func (h *Handler) movimientoPropio(w http.ResponseWriter, r *http.Request, dni int32) (int32, service.NuevaTransaccion, bool) {
	idInt, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return 0, service.NuevaTransaccion{}, false
	}
	id := int32(idInt)

	n, err := h.svc.ObtenerTransaccion(r.Context(), id)
	if errors.Is(err, service.ErrNoExiste) || (err == nil && n.DniUsuario != dni) {
		http.Error(w, "No existe ese movimiento", http.StatusNotFound)
		return 0, service.NuevaTransaccion{}, false
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al buscar el movimiento", http.StatusInternalServerError)
		return 0, service.NuevaTransaccion{}, false
	}
	return id, n, true
}

// datosDelForm junta lo que escribió el usuario. Lo usan Guardar y GuardarEdicion.
func datosDelForm(r *http.Request) vistas.DatosForm {
	return vistas.DatosForm{
		Tipo:        r.FormValue("tipo"),
		Monto:       r.FormValue("monto"),
		Descripcion: r.FormValue("descripcion"),
		Fecha:       r.FormValue("fecha"),
		Grupo:       r.FormValue("grupo"),
	}
}

func (h *Handler) Editar(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	id, n, ok := h.movimientoPropio(w, r, dni)
	if !ok {
		return
	}
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el movimiento", http.StatusInternalServerError)
		return
	}

	d := vistas.DatosForm{
		Tipo:        n.Tipo,
		Monto:       n.Monto,
		Descripcion: n.Descripcion,
		Fecha:       n.Fecha.Format("2006-01-02"),
	}
	if n.IDGrupo != nil {
		d.Grupo = strconv.Itoa(int(*n.IDGrupo))
	}
	vistas.Editar(id, grupos, d).Render(r.Context(), w)
}

func (h *Handler) GuardarEdicion(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	id, _, ok := h.movimientoPropio(w, r, dni)
	if !ok {
		return
	}
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al guardar", http.StatusInternalServerError)
		return
	}

	r.ParseForm()
	r.Form.Set("dni", strconv.Itoa(int(dni)))
	d := datosDelForm(r)

	n, err := leerFormulario(r)
	if err != nil {
		vistas.FormEditar(id, grupos, d, "Revisá la fecha y el grupo").Render(r.Context(), w)
		return
	}
	err = h.svc.EditarTransaccion(r.Context(), id, n)
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormEditar(id, grupos, d, mensajeValidacion(err)).Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		vistas.FormEditar(id, grupos, d, "No se pudo guardar, probá de nuevo").Render(r.Context(), w)
		return
	}
	w.Header().Set("HX-Redirect", "/historial")
}

func (h *Handler) Borrar(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	id, _, ok := h.movimientoPropio(w, r, dni)
	if !ok {
		return
	}
	if err := h.svc.BorrarTransaccion(r.Context(), id); err != nil {
		log.Println(err)
		http.Error(w, "No se pudo borrar", http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Redirect", "/historial")
}

// GET /ajustes/piso: la tarjeta (la usa "Cancelar")
func (h *Handler) TarjetaPiso(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el piso", http.StatusInternalServerError)
		return
	}
	vistas.TarjetaPiso(e.Piso).Render(r.Context(), w)
}

// GET /ajustes/piso/editar: el formulario, con el piso actual ya escrito
func (h *Handler) EditarPiso(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el piso", http.StatusInternalServerError)
		return
	}
	valor := ""
	if e.Piso != nil {
		valor = strconv.FormatFloat(*e.Piso, 'f', -1, 64)
	}
	vistas.FormPiso(valor, "").Render(r.Context(), w)
}

// PUT /ajustes/piso: guarda y devuelve la tarjeta actualizada
func (h *Handler) GuardarPiso(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	valor := r.FormValue("piso")
	piso, err := strconv.ParseFloat(valor, 64)
	if err != nil {
		vistas.FormPiso(valor, "Escribí un número").Render(r.Context(), w)
		return
	}
	err = h.svc.CambiarPiso(r.Context(), dni, &piso)
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormPiso(valor, mensajeValidacion(err)).Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		vistas.FormPiso(valor, "No se pudo guardar, probá de nuevo").Render(r.Context(), w)
		return
	}
	vistas.TarjetaPiso(&piso).Render(r.Context(), w)
}

// DELETE /ajustes/piso: lo quita y devuelve la tarjeta vacía
func (h *Handler) QuitarPiso(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	if err := h.svc.CambiarPiso(r.Context(), dni, nil); err != nil {
		log.Println(err)
		http.Error(w, "No se pudo quitar el piso", http.StatusInternalServerError)
		return
	}
	vistas.TarjetaPiso(nil).Render(r.Context(), w)
}

// GET /ajustes/tope
func (h *Handler) TarjetaTope(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el tope", http.StatusInternalServerError)
		return
	}
	vistas.TarjetaTope(e).Render(r.Context(), w)
}

// GET /ajustes/tope/editar
func (h *Handler) EditarTope(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el tope", http.StatusInternalServerError)
		return
	}
	// Si no hay tope: de hoy a dentro de una semana
	monto := ""
	inicio := hoy().Format("2006-01-02")
	fin := hoy().AddDate(0, 0, 7).Format("2006-01-02")
	if e.MontoTope != nil && e.TopeInicio != nil && e.TopeFin != nil {
		monto = strconv.FormatFloat(*e.MontoTope, 'f', -1, 64)
		inicio = e.TopeInicio.Format("2006-01-02")
		fin = e.TopeFin.Format("2006-01-02")
	}
	vistas.FormTope(monto, inicio, fin, "").Render(r.Context(), w)
}

// PUT /ajustes/tope
func (h *Handler) GuardarTope(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	montoTxt := r.FormValue("monto")
	inicioTxt := r.FormValue("inicio")
	finTxt := r.FormValue("fin")

	monto, err := strconv.ParseFloat(montoTxt, 64)
	if err != nil {
		vistas.FormTope(montoTxt, inicioTxt, finTxt, "Escribí un número").Render(r.Context(), w)
		return
	}
	inicio, err1 := time.Parse("2006-01-02", inicioTxt)
	fin, err2 := time.Parse("2006-01-02", finTxt)
	if err1 != nil || err2 != nil {
		vistas.FormTope(montoTxt, inicioTxt, finTxt, "Revisá las fechas").Render(r.Context(), w)
		return
	}

	err = h.svc.CambiarTope(r.Context(), dni, &service.Tope{Monto: monto, Inicio: inicio, Fin: fin})
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormTope(montoTxt, inicioTxt, finTxt, mensajeValidacion(err)).Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		vistas.FormTope(montoTxt, inicioTxt, finTxt, "No se pudo guardar, probá de nuevo").Render(r.Context(), w)
		return
	}
	h.TarjetaTope(w, r) // vuelve a leer el estado y dibuja la tarjeta actualizada
}

// DELETE /ajustes/tope
func (h *Handler) QuitarTope(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	if err := h.svc.CambiarTope(r.Context(), dni, nil); err != nil {
		log.Println(err)
		http.Error(w, "No se pudo quitar el tope", http.StatusInternalServerError)
		return
	}
	h.TarjetaTope(w, r)
}

// GET /login
func (h *Handler) LoginPagina(w http.ResponseWriter, r *http.Request) {
	vistas.Login("", "").Render(r.Context(), w)
}

// POST /login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	dniTxt := r.FormValue("dni")
	clave := r.FormValue("clave")

	dniInt, err := strconv.Atoi(dniTxt)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		vistas.Login(dniTxt, "DNI o contraseña incorrectos").Render(r.Context(), w)
		return
	}

	token, err := h.svc.IniciarSesion(r.Context(), int32(dniInt), clave)
	if errors.Is(err, service.ErrDemasiadosIntentos) {
		w.WriteHeader(http.StatusTooManyRequests) // 429
		vistas.Login(dniTxt, "Demasiados intentos. Probá de nuevo en 15 minutos").Render(r.Context(), w)
		return
	}
	if errors.Is(err, service.ErrCredenciales) {
		w.WriteHeader(http.StatusUnauthorized)
		vistas.Login(dniTxt, "DNI o contraseña incorrectos").Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al ingresar", http.StatusInternalServerError)
		return
	}

	ponerCookieSesion(w, token)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// claveCtx es un tipo propio para la clave del contexto, así no choca con claves de otras librerías.
type claveCtx string

const claveDni claveCtx = "dni"

// RequiereSesion envuelve un handler: si no hay sesión válida, manda a /login.
// Si la hay, guarda el DNI en el contexto del pedido y llama al handler.
func (h *Handler) RequiereSesion(siguiente http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("sesion")
		if err != nil { // no hay cookie
			irALogin(w, r)
			return
		}
		dni, err := h.svc.UsuarioDeSesion(r.Context(), c.Value)
		if errors.Is(err, service.ErrNoExiste) { // token inventado o vencido
			irALogin(w, r)
			return
		}
		if err != nil {
			log.Println(err)
			http.Error(w, "Error al revisar la sesión", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), claveDni, dni)
		siguiente(w, r.WithContext(ctx))
	}
}

// irALogin redirige: con HX-Redirect si el pedido vino de HTMX, con un redirect común si no.
func irALogin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// dniDe devuelve el DNI que guardó RequiereSesion.
func dniDe(r *http.Request) int32 {
	return r.Context().Value(claveDni).(int32)
}

func ponerCookieSesion(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "sesion",
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(30 * 24 * time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   produccion, // en el deploy va true
	})
}

// GET /registro
func (h *Handler) RegistroPagina(w http.ResponseWriter, r *http.Request) {
	vistas.Registro(vistas.DatosRegistro{}, "").Render(r.Context(), w)
}

// POST /registro: crea la cuenta y ya deja la sesión iniciada
func (h *Handler) Registro(w http.ResponseWriter, r *http.Request) {
	d := vistas.DatosRegistro{
		Dni:      r.FormValue("dni"),
		Nombre:   r.FormValue("nombre"),
		Apellido: r.FormValue("apellido"),
	}
	clave := r.FormValue("clave")

	dniInt, err := strconv.Atoi(d.Dni)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		vistas.Registro(d, "El DNI tiene que ser solo números").Render(r.Context(), w)
		return
	}
	err = h.svc.Registrar(r.Context(), int32(dniInt), d.Nombre, d.Apellido, clave)
	if errors.Is(err, service.ErrValidacion) {
		w.WriteHeader(http.StatusBadRequest)
		vistas.Registro(d, mensajeValidacion(err)).Render(r.Context(), w)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al crear la cuenta", http.StatusInternalServerError)
		return
	}

	token, err := h.svc.IniciarSesion(r.Context(), int32(dniInt), clave)
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusSeeOther) // la cuenta se creó: que ingrese a mano
		return
	}
	ponerCookieSesion(w, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// POST /salir: borra la sesión de la base y la cookie del navegador
func (h *Handler) Salir(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("sesion"); err == nil {
		if err := h.svc.CerrarSesion(r.Context(), c.Value); err != nil {
			log.Println(err)
		}
	}
	http.SetCookie(w, &http.Cookie{Name: "sesion", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// grupoPropio lee el id de la dirección y devuelve el grupo solo si el usuario es miembro.
func (h *Handler) grupoPropio(w http.ResponseWriter, r *http.Request, dni int32) (service.Grupo, bool) {
	idInt, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return service.Grupo{}, false
	}
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return service.Grupo{}, false
	}
	for _, g := range grupos {
		if g.ID == int32(idInt) {
			return g, true
		}
	}
	http.Error(w, "No existe ese grupo", http.StatusNotFound)
	return service.Grupo{}, false
}

// POST /grupos/{id}/miembros
func (h *Handler) AgregarMiembro(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	g, ok := h.grupoPropio(w, r, dni) // solo un miembro puede agregar gente
	if !ok {
		return
	}

	exito, problema := "", ""
	nuevo, err := strconv.Atoi(r.FormValue("dni"))
	if err != nil {
		problema = "El DNI tiene que ser solo números"
	} else {
		err = h.svc.Invitar(r.Context(), g.ID, dni, int32(nuevo))
		switch {
		case errors.Is(err, service.ErrValidacion):
			problema = mensajeValidacion(err)
		case err != nil:
			log.Println(err)
			problema = "No se pudo invitar, probá de nuevo"
		default:
			exito = "Invitación enviada. Va a aparecer en el grupo cuando la acepte"
		}
	}
	h.renderMiembros(w, r, g, dni, exito, problema)
}

// POST /grupos/{id}/salir
func (h *Handler) SalirDeGrupo(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	g, ok := h.grupoPropio(w, r, dni)
	if !ok {
		return
	}
	if err := h.svc.SalirDeGrupo(r.Context(), g.ID, dni); err != nil {
		log.Println(err)
		http.Error(w, "No se pudo salir del grupo", http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Redirect", "/grupos")
}

func (h *Handler) CambiarClave(w http.ResponseWriter, r *http.Request) {
	err := h.svc.CambiarClave(r.Context(), dniDe(r), r.FormValue("actual"), r.FormValue("nueva"))
	switch {
	case errors.Is(err, service.ErrValidacion):
		vistas.FormClave(mensajeValidacion(err), false).Render(r.Context(), w)
	case err != nil:
		log.Println(err)
		http.Error(w, "error interno", http.StatusInternalServerError)
	default:
		vistas.FormClave("", true).Render(r.Context(), w)
	}
}

func (h *Handler) VincularTelegram(w http.ResponseWriter, r *http.Request) {
	codigo, err := h.svc.GenerarCodigoTelegram(r.Context(), dniDe(r))
	if err != nil {
		log.Println(err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	vistas.TarjetaTelegram(false, codigo).Render(r.Context(), w)
}

func (h *Handler) DesvincularTelegram(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DesvincularTelegram(r.Context(), dniDe(r)); err != nil {
		log.Println(err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	vistas.TarjetaTelegram(false, "").Render(r.Context(), w)
}

func (h *Handler) AceptarInvitacion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = h.svc.AceptarInvitacion(r.Context(), int32(id), dniDe(r))
	if errors.Is(err, service.ErrNoExiste) {
		w.Header().Set("HX-Redirect", "/grupos") // ya no existía: volvemos a Grupos, que se ve actualizado
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "No se pudo aceptar", http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Redirect", fmt.Sprintf("/grupos/%d", id))
}

func (h *Handler) RechazarInvitacion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := h.svc.RechazarInvitacion(r.Context(), int32(id), dniDe(r)); err != nil {
		log.Println(err)
		http.Error(w, "No se pudo rechazar", http.StatusInternalServerError)
		return
	}
	// Respuesta vacía con 200: HTMX reemplaza la tarjeta por nada.
}

// renderMiembros vuelve a dibujar la tarjeta de miembros con un mensaje.
func (h *Handler) renderMiembros(w http.ResponseWriter, r *http.Request, g service.Grupo, dni int32, exito, problema string) {
	aportes, err := h.svc.ListarAportes(r.Context(), g.ID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los miembros", http.StatusInternalServerError)
		return
	}
	admin, err := h.svc.AdminDeGrupo(r.Context(), g.ID)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los miembros", http.StatusInternalServerError)
		return
	}
	vistas.Miembros(g.ID, admin, dni, aportes, exito, problema).Render(r.Context(), w)
}

// POST /grupos/{id}/miembros/{dni}/quitar
func (h *Handler) QuitarMiembro(w http.ResponseWriter, r *http.Request) {
	dni := dniDe(r)
	g, ok := h.grupoPropio(w, r, dni)
	if !ok {
		return
	}

	exito, problema := "", ""
	miembro, err := strconv.Atoi(r.PathValue("dni"))
	if err != nil {
		problema = "DNI inválido"
	} else {
		err = h.svc.QuitarMiembro(r.Context(), g.ID, dni, int32(miembro))
		switch {
		case errors.Is(err, service.ErrValidacion):
			problema = mensajeValidacion(err)
		case err != nil:
			log.Println(err)
			problema = "No se pudo quitar, probá de nuevo"
		default:
			exito = "Listo, ya no está en el grupo"
		}
	}
	h.renderMiembros(w, r, g, dni, exito, problema)
}
