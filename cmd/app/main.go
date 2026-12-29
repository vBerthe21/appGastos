package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vBerthe21/appGastos/internal/db"
	"github.com/vBerthe21/appGastos/internal/service"
	"github.com/vBerthe21/appGastos/internal/web"
)

func main() {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("falta la variable DATABASE_URL")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	queries := db.New(pool)
	svc := service.New(queries)
	h := web.NewHandler(svc)
	bot := web.NewBot(svc, os.Getenv("TELEGRAM_SECRETO"))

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
	mux.HandleFunc("POST /ajustes/telegram", auth(h.VincularTelegram))
	mux.HandleFunc("DELETE /ajustes/telegram", auth(h.DesvincularTelegram))
	mux.HandleFunc("POST /telegram", bot.Webhook)

	// Pantallas
	mux.HandleFunc("GET /{$}", auth(h.Inicio))
	mux.HandleFunc("GET /grupos", auth(h.Grupos))
	mux.HandleFunc("GET /grupos/{id}", auth(h.GrupoDetalle))
	mux.HandleFunc("GET /historial", auth(h.Historial))
	mux.HandleFunc("GET /ajustes", auth(h.Ajustes))
	mux.HandleFunc("POST /invitaciones/{id}/aceptar", auth(h.AceptarInvitacion))
	mux.HandleFunc("POST /invitaciones/{id}/rechazar", auth(h.RechazarInvitacion))

	// Cargar, editar y borrar movimientos
	mux.HandleFunc("GET /cargar", auth(h.Cargar))
	mux.HandleFunc("POST /cargar", auth(h.Guardar))
	mux.HandleFunc("GET /movimientos/{id}", auth(h.Editar))
	mux.HandleFunc("PUT /movimientos/{id}", auth(h.GuardarEdicion))
	mux.HandleFunc("DELETE /movimientos/{id}", auth(h.Borrar))
	mux.HandleFunc("POST /grupos", auth(h.CrearGrupo))
	mux.HandleFunc("POST /grupos/{id}/miembros", auth(h.AgregarMiembro))
	mux.HandleFunc("POST /grupos/{id}/salir", auth(h.SalirDeGrupo))
	mux.HandleFunc("POST /grupos/{id}/miembros/{dni}/quitar", auth(h.QuitarMiembro))

	// Piso y tope
	mux.HandleFunc("GET /ajustes/piso", auth(h.TarjetaPiso))
	mux.HandleFunc("GET /ajustes/piso/editar", auth(h.EditarPiso))
	mux.HandleFunc("PUT /ajustes/piso", auth(h.GuardarPiso))
	mux.HandleFunc("DELETE /ajustes/piso", auth(h.QuitarPiso))
	mux.HandleFunc("GET /ajustes/tope", auth(h.TarjetaTope))
	mux.HandleFunc("GET /ajustes/tope/editar", auth(h.EditarTope))
	mux.HandleFunc("PUT /ajustes/tope", auth(h.GuardarTope))
	mux.HandleFunc("DELETE /ajustes/tope", auth(h.QuitarTope))
	mux.HandleFunc("POST /ajustes/clave", auth(h.CambiarClave))

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080" // en tu compu no existe PORT: seguimos usando 8080
	}
	log.Fatal(http.ListenAndServe(":"+puerto, mux))
}
