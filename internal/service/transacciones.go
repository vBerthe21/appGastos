package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vBerthe21/appGastos/internal/db"
)

type Transaccion struct {
	Nombre      string
	Apellido    string
	ID          int32
	Fecha       time.Time
	Monto       float64
	Tipo        string
	Descripcion string
	Grupo       string
}

type Service struct {
	q *db.Queries
}

func New(q *db.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ListarPorGrupo(ctx context.Context, idGrupo int32) ([]Transaccion, error) {
	filas, err := s.q.ListarTransaccionesPorGrupo(ctx, pgtype.Int4{Int32: idGrupo, Valid: true})
	if err != nil {
		return nil, err
	}
	var transacciones []Transaccion
	for _, t := range filas {
		monto, err := t.Monto.Float64Value()
		if err != nil {
			return nil, err
		}
		transacciones = append(transacciones, Transaccion{
			Nombre:      t.Nombre,
			Apellido:    t.Apellido,
			ID:          t.ID,
			Fecha:       t.Fecha.Time,
			Monto:       monto.Float64,
			Tipo:        t.Tipo,
			Descripcion: t.Descripcion.String,
			Grupo:       "", // No se obtiene el nombre del grupo en esta consulta
		})
	}
	return transacciones, nil
}

func (s *Service) ListarPorUsuario(ctx context.Context, dniUsuario int32) ([]Transaccion, error) {
	filas, err := s.q.ListarTransaccionesPorUsuario(ctx, dniUsuario)
	if err != nil {
		return nil, err
	}
	var transacciones []Transaccion
	for _, t := range filas {
		monto, err := t.Monto.Float64Value()
		if err != nil {
			return nil, err
		}
		transacciones = append(transacciones, Transaccion{
			Nombre:      t.Nombre,
			Apellido:    t.Apellido,
			ID:          t.ID,
			Fecha:       t.Fecha.Time,
			Monto:       monto.Float64,
			Tipo:        t.Tipo,
			Descripcion: t.Descripcion.String,
			Grupo:       t.Grupo,
		})
	}
	return transacciones, nil
}
