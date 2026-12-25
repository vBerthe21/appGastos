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

	mux := http.NewServeMux()

	mux.HandleFunc("GET /grupos/{id}/transacciones", h.ListarTransaccionesGrupo)
	mux.HandleFunc("GET /usuarios/{dni}/transacciones", h.ListarTransaccionesUsuario)
	mux.HandleFunc("POST /transacciones", h.CrearTransaccion)
	mux.HandleFunc("DELETE /transacciones/{id}", h.BorrarTransaccion)
	mux.HandleFunc("PUT /transacciones/{id}", h.EditarTransaccion)
	mux.HandleFunc("GET /usuarios/{dni}/estado", h.EstadoUsuario)
	mux.HandleFunc("GET /usuarios/{dni}/grupos", h.ListarGrupos)
	mux.HandleFunc("GET /grupos/{id}/aportes", h.ListarAportes)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("internal/web/static"))))
	mux.HandleFunc("GET /{$}", h.Inicio)
	mux.HandleFunc("GET /grupos", h.Grupos)
	mux.HandleFunc("GET /grupos/{id}", h.GrupoDetalle)
	mux.HandleFunc("GET /historial", h.Historial)
	mux.HandleFunc("GET /cargar", h.Cargar)
	mux.HandleFunc("POST /cargar", h.Guardar)
	mux.HandleFunc("GET /ajustes", h.Ajustes)
	mux.HandleFunc("GET /movimientos/{id}", h.Editar)
	mux.HandleFunc("PUT /movimientos/{id}", h.GuardarEdicion)
	mux.HandleFunc("DELETE /movimientos/{id}", h.Borrar)
	mux.HandleFunc("GET /ajustes/piso", h.TarjetaPiso)
	mux.HandleFunc("GET /ajustes/piso/editar", h.EditarPiso)
	mux.HandleFunc("PUT /ajustes/piso", h.GuardarPiso)
	mux.HandleFunc("DELETE /ajustes/piso", h.QuitarPiso)
	mux.HandleFunc("GET /ajustes/tope", h.TarjetaTope)
	mux.HandleFunc("GET /ajustes/tope/editar", h.EditarTope)
	mux.HandleFunc("PUT /ajustes/tope", h.GuardarTope)
	mux.HandleFunc("DELETE /ajustes/tope", h.QuitarTope)
	log.Fatal(http.ListenAndServe(":8080", mux))

}
