package web

import (
	"net/http"

	"github.com/vBerthe21/appGastos/internal/service"
)

// Rutas arma el router con todas las rutas de la app.
// Está acá (y no en main.go) para que los tests puedan armar la app entera
// y mandarle pedidos sin levantar un servidor de verdad.
func Rutas(svc *service.Service, secretoTelegram string) http.Handler {
	h := NewHandler(svc)
	bot := NewBot(svc, secretoTelegram)

	mux := http.NewServeMux()
	auth := h.RequiereSesion

	// Públicas: no piden sesión
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("internal/web/static"))))
	// El service worker tiene que estar en la raíz: solo controla las páginas
	// que están "debajo" de su dirección, y en /static/ solo controlaría /static/.
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "internal/web/static/sw.js")
	})
	mux.HandleFunc("GET /.well-known/assetlinks.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "internal/web/static/assetlinks.json")
	})
	mux.HandleFunc("GET /login", h.LoginPagina)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("GET /registro", h.RegistroPagina)
	mux.HandleFunc("POST /registro", h.Registro)
	mux.HandleFunc("POST /salir", h.Salir)
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /telegram", bot.Webhook)

	// Pantallas
	mux.HandleFunc("GET /{$}", auth(h.Inicio))
	mux.HandleFunc("GET /grupos", auth(h.Grupos))
	mux.HandleFunc("GET /grupos/{id}", auth(h.GrupoDetalle))
	mux.HandleFunc("GET /historial", auth(h.Historial))
	mux.HandleFunc("GET /ajustes", auth(h.Ajustes))

	// Cargar, editar y borrar movimientos
	mux.HandleFunc("GET /cargar", auth(h.Cargar))
	mux.HandleFunc("POST /cargar", auth(h.Guardar))
	mux.HandleFunc("GET /movimientos/{id}", auth(h.Editar))
	mux.HandleFunc("PUT /movimientos/{id}", auth(h.GuardarEdicion))
	mux.HandleFunc("DELETE /movimientos/{id}", auth(h.Borrar))

	// Grupos e invitaciones
	mux.HandleFunc("POST /grupos", auth(h.CrearGrupo))
	mux.HandleFunc("POST /grupos/{id}/miembros", auth(h.AgregarMiembro))
	mux.HandleFunc("POST /grupos/{id}/salir", auth(h.SalirDeGrupo))
	mux.HandleFunc("POST /grupos/{id}/miembros/{dni}/quitar", auth(h.QuitarMiembro))
	mux.HandleFunc("POST /invitaciones/{id}/aceptar", auth(h.AceptarInvitacion))
	mux.HandleFunc("POST /invitaciones/{id}/rechazar", auth(h.RechazarInvitacion))

	// Ajustes: piso, tope, contraseña y Telegram
	mux.HandleFunc("GET /ajustes/piso", auth(h.TarjetaPiso))
	mux.HandleFunc("GET /ajustes/piso/editar", auth(h.EditarPiso))
	mux.HandleFunc("PUT /ajustes/piso", auth(h.GuardarPiso))
	mux.HandleFunc("DELETE /ajustes/piso", auth(h.QuitarPiso))
	mux.HandleFunc("GET /ajustes/tope", auth(h.TarjetaTope))
	mux.HandleFunc("GET /ajustes/tope/editar", auth(h.EditarTope))
	mux.HandleFunc("PUT /ajustes/tope", auth(h.GuardarTope))
	mux.HandleFunc("DELETE /ajustes/tope", auth(h.QuitarTope))
	mux.HandleFunc("POST /ajustes/clave", auth(h.CambiarClave))
	mux.HandleFunc("POST /ajustes/telegram", auth(h.VincularTelegram))
	mux.HandleFunc("DELETE /ajustes/telegram", auth(h.DesvincularTelegram))

	return mux
}
