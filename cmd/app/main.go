package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vBerthe21/appGastos/internal/db"
)

func main() {
	ctx := context.Background()
	url := "postgres://appgastos:appgastos@localhost:5432/appgastos"
	pool, err := pgxpool.New(ctx, url)

	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()
	queries := db.New(pool)

	filas, err := queries.ListarTransaccionesPorGrupo(ctx, pgtype.Int4{Int32: 1, Valid: true})
	if err != nil {
		log.Fatal(err)
	}

	for _, f := range filas {
		monto, err := f.Monto.Float64Value()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d | %s | %s %s | %s | %.2f | %s\n",
			f.ID,
			f.Fecha.Time.Format("02/01/2006"),
			f.Nombre, f.Apellido,
			f.Tipo,
			monto.Float64,
			f.Descripcion.String)
	}
}
