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
	rutas := web.Rutas(svc, os.Getenv("TELEGRAM_SECRETO"))

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080" // en tu compu no existe PORT: seguimos usando 8080
	}
	log.Fatal(http.ListenAndServe(":"+puerto, rutas))
}
