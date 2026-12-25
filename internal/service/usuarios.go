package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vBerthe21/appGastos/internal/db"
)

type Tope struct {
	Monto  float64
	Inicio time.Time
	Fin    time.Time
}

type Estado struct {
	Nombre     string
	Apellido   string
	Dinero     float64
	Piso       *float64
	EstadoPiso string
	MontoTope  *float64
	Gastado    float64
	EstadoTope string
	TopeInicio *time.Time
	TopeFin    *time.Time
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

	var topeInicio *time.Time
	if fila.FechaInicioTope.Valid {
		t := fila.FechaInicioTope.Time
		topeInicio = &t
	}
	var topeFin *time.Time
	if fila.FechaFinTope.Valid {
		t := fila.FechaFinTope.Time
		topeFin = &t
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
		TopeInicio: topeInicio,
		TopeFin:    topeFin,
	}, nil

}

// CambiarPiso pone un piso nuevo, o lo quita si piso es nil.
func (s *Service) CambiarPiso(ctx context.Context, dni int32, piso *float64) error {
	var p pgtype.Numeric // sin Valid = NULL
	if piso != nil {
		if *piso <= 0 {
			return fmt.Errorf("%w: el piso tiene que ser mayor a 0", ErrValidacion)
		}
		if err := p.Scan(strconv.FormatFloat(*piso, 'f', 2, 64)); err != nil {
			return err
		}
	}
	filas, err := s.q.CambiarPiso(ctx, db.CambiarPisoParams{Dni: dni, Piso: p})
	if err != nil {
		return err
	}
	if filas == 0 {
		return fmt.Errorf("%w: usuario %d", ErrNoExiste, dni)
	}
	return nil
}

// CambiarTope pone un tope nuevo, o lo quita si t es nil.
func (s *Service) CambiarTope(ctx context.Context, dni int32, t *Tope) error {
	var monto pgtype.Numeric
	var ini, fin pgtype.Date
	if t != nil {
		if t.Monto <= 0 {
			return fmt.Errorf("%w: el tope tiene que ser mayor a 0", ErrValidacion)
		}
		if t.Fin.Before(t.Inicio) {
			return fmt.Errorf("%w: la fecha de fin no puede ser anterior a la de inicio", ErrValidacion)
		}
		if err := monto.Scan(strconv.FormatFloat(t.Monto, 'f', 2, 64)); err != nil {
			return err
		}
		ini = pgtype.Date{Time: t.Inicio, Valid: true}
		fin = pgtype.Date{Time: t.Fin, Valid: true}
	}
	filas, err := s.q.CambiarTope(ctx, db.CambiarTopeParams{
		Dni: dni, MontoTope: monto, FechaInicioTope: ini, FechaFinTope: fin,
	})
	if err != nil {
		return err
	}
	if filas == 0 {
		return fmt.Errorf("%w: usuario %d", ErrNoExiste, dni)
	}
	return nil
}
