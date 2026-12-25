package web

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/vBerthe21/appGastos/internal/service"
	"github.com/vBerthe21/appGastos/internal/web/vistas"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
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

func (h *Handler) ListarTransaccionesGrupo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.ParseInt(id, 10, 32)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	filas, err := h.svc.ListarPorGrupo(r.Context(), int32(idInt))
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al listar transacciones", http.StatusInternalServerError)
		return
	}

	for _, t := range filas {
		fmt.Fprintf(w, "%d | %s | %s %s | %s | %.2f | %s\n",
			t.ID,
			t.Fecha.Format("02/01/2006"),
			t.Nombre,
			t.Apellido,
			t.Tipo,
			t.Monto,
			t.Descripcion)
	}
}

func (h *Handler) ListarTransaccionesUsuario(w http.ResponseWriter, r *http.Request) {
	dni := r.PathValue("dni")
	dniInt, err := strconv.ParseInt(dni, 10, 32)
	if err != nil {
		http.Error(w, "DNI inválido", http.StatusBadRequest)
		return
	}
	filas, err := h.svc.ListarPorUsuario(r.Context(), int32(dniInt))
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al listar transacciones", http.StatusInternalServerError)
		return
	}

	for _, t := range filas {
		fmt.Fprintf(w, "%d | %s | %s %s | %s | %.2f | %s | %s\n",
			t.ID,
			t.Fecha.Format("02/01/2006"),
			t.Nombre,
			t.Apellido,
			t.Tipo,
			t.Monto,
			t.Descripcion,
			t.Grupo)
	}
}

func (h *Handler) CrearTransaccion(w http.ResponseWriter, r *http.Request) {
	n, err := leerFormulario(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := h.svc.CrearTransaccion(r.Context(), n)
	if err != nil {
		if errors.Is(err, service.ErrValidacion) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println(err)
		http.Error(w, "Error al crear la transacción", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Transacción creada con id %d\n", id)
}

func (h *Handler) BorrarTransaccion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.ParseInt(id, 10, 32)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	err = h.svc.BorrarTransaccion(r.Context(), int32(idInt))

	if err != nil {
		if errors.Is(err, service.ErrNoExiste) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.Println(err)
		http.Error(w, "Error al borrar la transacción", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) EditarTransaccion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	n, err := leerFormulario(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.svc.EditarTransaccion(r.Context(), int32(id), n)
	if err != nil {
		if errors.Is(err, service.ErrValidacion) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrNoExiste) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.Println(err)
		http.Error(w, "Error al editar la transacción", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) EstadoUsuario(w http.ResponseWriter, r *http.Request) {
	dni, err := strconv.ParseInt(r.PathValue("dni"), 10, 32)
	if err != nil {
		http.Error(w, "DNI inválido", http.StatusBadRequest)
		return
	}

	e, err := h.svc.EstadoUsuario(r.Context(), int32(dni))
	if err != nil {
		if errors.Is(err, service.ErrNoExiste) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.Println(err)
		http.Error(w, "Error al obtener el estado", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "%s %s | dinero: %.2f\n", e.Nombre, e.Apellido, e.Dinero)

	if e.Piso != nil {
		fmt.Fprintf(w, "piso: %s (%.2f)\n", e.EstadoPiso, *e.Piso)
	} else {
		fmt.Fprintf(w, "piso: %s\n", e.EstadoPiso)
	}

	if e.MontoTope != nil {
		fmt.Fprintf(w, "tope: %s (gastado %.2f de %.2f)\n", e.EstadoTope, e.Gastado, *e.MontoTope)
	} else {
		fmt.Fprintf(w, "tope: %s\n", e.EstadoTope)
	}
}

func (h *Handler) ListarGrupos(w http.ResponseWriter, r *http.Request) {
	dni, err := strconv.ParseInt(r.PathValue("dni"), 10, 32)
	if err != nil {
		http.Error(w, "DNI inválido", http.StatusBadRequest)
		return
	}

	grupos, err := h.svc.ListarGrupos(r.Context(), int32(dni))
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al listar los grupos", http.StatusInternalServerError)
		return
	}

	if len(grupos) == 0 {
		fmt.Fprintln(w, "No estás en ningún grupo")
		return
	}
	for _, g := range grupos {
		fmt.Fprintf(w, "%d | %s | gastado este mes: %.2f | vos: %.2f\n",
			g.ID, g.Nombre, g.GastadoMes, g.AporteUsuario)
	}
}

func (h *Handler) ListarAportes(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.ParseInt(id, 10, 32)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	aportes, err := h.svc.ListarAportes(r.Context(), int32(idInt))
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al listar los aportes", http.StatusInternalServerError)
		return
	}

	if len(aportes) == 0 {
		fmt.Fprintln(w, "El grupo no existe o no tiene miembros")
		return
	}
	for _, a := range aportes {
		fmt.Fprintf(w, "%s | gastado este mes: %.2f\n",
			a.Nombre, a.GastadoMes)
	}
}

func (h *Handler) Inicio(w http.ResponseWriter, r *http.Request) {
	const dni = 22222 // fijo hasta que haya login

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
	const dni = 22222
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los grupos", http.StatusInternalServerError)
		return
	}
	vistas.Grupos(grupos).Render(r.Context(), w)
}

func (h *Handler) GrupoDetalle(w http.ResponseWriter, r *http.Request) {
	const dni = 22222
	idInt, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	id := int32(idInt)

	// Buscamos el grupo entre los del usuario: si no es suyo, no lo ve
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return
	}
	var grupo *service.Grupo
	for i := range grupos {
		if grupos[i].ID == id {
			grupo = &grupos[i]
		}
	}
	if grupo == nil {
		http.Error(w, "No existe ese grupo", http.StatusNotFound)
		return
	}

	aportes, err := h.svc.ListarAportes(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return
	}
	movs, err := h.svc.ListarPorGrupo(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el grupo", http.StatusInternalServerError)
		return
	}
	vistas.GrupoDetalle(*grupo, aportes, movs).Render(r.Context(), w)
}

func (h *Handler) Historial(w http.ResponseWriter, r *http.Request) {
	const dni = 22222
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
	const dni = 22222
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar el formulario", http.StatusInternalServerError)
		return
	}
	d := vistas.DatosForm{Tipo: "G", Fecha: time.Now().Format("2006-01-02")}
	vistas.Cargar(grupos, d).Render(r.Context(), w)
}

func (h *Handler) Guardar(w http.ResponseWriter, r *http.Request) {
	const dni = 22222
	grupos, err := h.svc.ListarGrupos(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al guardar", http.StatusInternalServerError)
		return
	}

	r.ParseForm()
	r.Form.Set("dni", strconv.Itoa(dni)) // el dni lo pone el servidor, nunca el navegador

	// Lo que escribió, para devolvérselo si algo falla
	d := datosDelForm(r)
	n, err := leerFormulario(r)
	if err != nil {
		vistas.FormCarga(grupos, d, "", "Revisá la fecha y el grupo").Render(r.Context(), w)
		return
	}
	_, err = h.svc.CrearTransaccion(r.Context(), n)
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormCarga(grupos, d, "", err.Error()).Render(r.Context(), w)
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
	const dni = 22222
	e, err := h.svc.EstadoUsuario(r.Context(), dni)
	if err != nil {
		log.Println(err)
		http.Error(w, "Error al cargar los ajustes", http.StatusInternalServerError)
		return
	}
	vistas.Ajustes(dni, e).Render(r.Context(), w)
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
	const dni = 22222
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
	const dni = 22222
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
	r.Form.Set("dni", strconv.Itoa(dni))
	d := datosDelForm(r)

	n, err := leerFormulario(r)
	if err != nil {
		vistas.FormEditar(id, grupos, d, "Revisá la fecha y el grupo").Render(r.Context(), w)
		return
	}
	err = h.svc.EditarTransaccion(r.Context(), id, n)
	if errors.Is(err, service.ErrValidacion) {
		vistas.FormEditar(id, grupos, d, err.Error()).Render(r.Context(), w)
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
	const dni = 22222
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
