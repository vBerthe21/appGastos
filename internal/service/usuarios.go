package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Estado struct {
	Nombre     string
	Apellido   string
	Dinero     float64
	Piso       *float64
	EstadoPiso string
	MontoTope  *float64
	Gastado    float64
	EstadoTope string
}

func (s *Service) EstadoUsuario(ctx context.Context, dni int32) (Estado, error) {
	fila, err := s.q.EstadoUsuario(ctx, dni)
	if errors.Is(err, pgx.ErrNoRows) {
		return Estado{}, fmt.Errorf("%w: usuario %d", ErrNoExiste, dni)
	}
	if err != nil {
		return Estado{}, err
	}

	dinero, err := fila.Dinero.Float64Value()
	if err != nil {
		return Estado{}, err
	}
	gastado, err := fila.Gastado.Float64Value()
	if err != nil {
		return Estado{}, err
	}

	var piso *float64
	if fila.Piso.Valid {
		v, err := fila.Piso.Float64Value()
		if err != nil {
			return Estado{}, err
		}
		p := v.Float64
		piso = &p
	}

	var montoTope *float64
	if fila.MontoTope.Valid {
		v, err := fila.MontoTope.Float64Value()
		if err != nil {
			return Estado{}, err
		}
		m := v.Float64
		montoTope = &m
	}

	return Estado{
		Nombre:     fila.Nombre,
		Apellido:   fila.Apellido,
		Dinero:     dinero.Float64,
		Piso:       piso,
		EstadoPiso: fila.EstadoPiso,
		MontoTope:  montoTope,
		Gastado:    gastado.Float64,
		EstadoTope: fila.EstadoTope,
	}, nil

}
