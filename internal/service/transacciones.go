package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vBerthe21/appGastos/internal/db"
)

type NuevaTransaccion struct {
	DniUsuario  int32
	IDGrupo     *int32
	Fecha       time.Time
	Tipo        string
	Monto       string
	Descripcion string
}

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
	q        *db.Queries
	intentos *intentos // contraseñas mal por DNI, para frenar a quien prueba muchas
}

func New(q *db.Queries) *Service {
	return &Service{q: q, intentos: nuevosIntentos()}
}

var ErrValidacion = errors.New("dato invalido")
var ErrNoExiste = errors.New("no existe")

// errorDeTrigger convierte el RAISE EXCEPTION de un trigger (código P0001) en ErrValidacion.
// Cualquier otro error lo deja como está.
func errorDeTrigger(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "P0001" {
		return fmt.Errorf("%w: %s", ErrValidacion, pgErr.Message)
	}
	return err
}

// primeraMayuscula: "supermercado" -> "Supermercado". Saca los espacios de los costados.
func primeraMayuscula(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	letra, tam := utf8.DecodeRuneInString(s) // la primera letra y cuántos bytes ocupa
	return string(unicode.ToUpper(letra)) + s[tam:]
}

func validarYConvertir(n NuevaTransaccion) (db.CrearTransaccionParams, error) {
	n.Descripcion = primeraMayuscula(n.Descripcion)
	validMonto, err := strconv.ParseFloat(n.Monto, 64)
	if validMonto <= 0 || err != nil {
		return db.CrearTransaccionParams{}, fmt.Errorf("%w: el monto tiene que ser mayor a 0", ErrValidacion)
	}
	var monto pgtype.Numeric
	if err := monto.Scan(n.Monto); err != nil {
		return db.CrearTransaccionParams{}, fmt.Errorf("%w: el monto tiene que ser mayor a 0", ErrValidacion)
	}
	var idGrupo pgtype.Int4
	if n.IDGrupo != nil {
		idGrupo = pgtype.Int4{Int32: *n.IDGrupo, Valid: true}
	}
	n.Tipo = strings.ToUpper(n.Tipo)
	if n.Tipo != "G" && n.Tipo != "I" {
		return db.CrearTransaccionParams{}, fmt.Errorf("%w: el tipo tiene que ser G o I", ErrValidacion)
	}

	return db.CrearTransaccionParams{
		DniUsuario:  n.DniUsuario,
		IDGrupo:     idGrupo,
		Fecha:       pgtype.Date{Time: n.Fecha, Valid: true},
		Tipo:        n.Tipo,
		Monto:       monto,
		Descripcion: pgtype.Text{String: n.Descripcion, Valid: n.Descripcion != ""},
	}, nil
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

func (s *Service) CrearTransaccion(ctx context.Context, n NuevaTransaccion) (int32, error) {
	params, err := validarYConvertir(n)
	if err != nil {
		return 0, err
	}
	id, err := s.q.CrearTransaccion(ctx, params)
	if err != nil {
		return 0, errorDeTrigger(err)
	}
	return id, nil
}

func (s *Service) BorrarTransaccion(ctx context.Context, id int32) error {
	filas, err := s.q.BorrarTransaccion(ctx, id)
	if err != nil {
		return err
	}
	if filas == 0 {
		return fmt.Errorf("%w: transaccion %d", ErrNoExiste, id)
	}
	return nil
}

func (s *Service) EditarTransaccion(ctx context.Context, id int32, n NuevaTransaccion) error {
	params, err := validarYConvertir(n)
	if err != nil {
		return err
	}
	filas, err := s.q.EditarTransaccion(ctx, db.EditarTransaccionParams{
		ID:          id,
		DniUsuario:  params.DniUsuario,
		IDGrupo:     params.IDGrupo,
		Fecha:       params.Fecha,
		Tipo:        params.Tipo,
		Monto:       params.Monto,
		Descripcion: params.Descripcion,
	})
	err = errorDeTrigger(err)
	if err != nil {
		return err
	}
	if filas == 0 {
		return fmt.Errorf("%w: transaccion %d", ErrNoExiste, id)
	}
	return nil
}

func (s *Service) ObtenerTransaccion(ctx context.Context, id int32) (NuevaTransaccion, error) {
	t, err := s.q.ObtenerTransaccion(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return NuevaTransaccion{}, fmt.Errorf("%w: transaccion %d", ErrNoExiste, id)
	}
	if err != nil {
		return NuevaTransaccion{}, err
	}

	monto, _ := t.Monto.Float64Value()
	n := NuevaTransaccion{
		DniUsuario:  t.DniUsuario,
		Fecha:       t.Fecha.Time,
		Tipo:        t.Tipo,
		Monto:       strconv.FormatFloat(monto.Float64, 'f', -1, 64), // 5000 -> "5000"
		Descripcion: t.Descripcion.String,                            // si es NULL queda ""
	}
	if t.IDGrupo.Valid {
		g := t.IDGrupo.Int32
		n.IDGrupo = &g
	}
	return n, nil
}
