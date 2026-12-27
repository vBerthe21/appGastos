package service

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vBerthe21/appGastos/internal/db"
)

type Grupo struct {
	ID            int32
	Nombre        string
	GastadoMes    float64
	AporteUsuario float64
}

type Aporte struct {
	Dni        int32
	Nombre     string
	Apellido   string
	GastadoMes float64
}

func (s *Service) ListarGrupos(ctx context.Context, dni int32) ([]Grupo, error) {
	filas, err := s.q.ListarGruposDeUsuario(ctx, dni)
	if err != nil {
		return nil, err
	}

	var grupos []Grupo
	for _, f := range filas {
		gastado, err := f.GastadoMes.Float64Value()
		if err != nil {
			return nil, err
		}
		aporte, err := f.AporteUsuario.Float64Value()
		if err != nil {
			return nil, err
		}
		grupos = append(grupos, Grupo{
			ID:            f.ID,
			Nombre:        f.Nombre,
			GastadoMes:    gastado.Float64,
			AporteUsuario: aporte.Float64,
		})
	}
	return grupos, nil
}

func (s *Service) ListarAportes(ctx context.Context, idGrupo int32) ([]Aporte, error) {
	filas, err := s.q.ListarAportesDeGrupo(ctx, idGrupo)
	if err != nil {
		return nil, err
	}
	var aportes []Aporte
	for _, f := range filas {
		gastado, err := f.GastadoMes.Float64Value()
		if err != nil {
			return nil, err
		}
		aportes = append(aportes, Aporte{
			Dni:        f.Dni,
			Nombre:     f.Nombre,
			Apellido:   f.Apellido,
			GastadoMes: gastado.Float64,
		})
	}
	return aportes, nil
}

// CrearGrupo crea el grupo con el usuario como primer miembro y devuelve su id.
func (s *Service) CrearGrupo(ctx context.Context, dni int32, nombre string) (int32, error) {
	nombre = primeraMayuscula(nombre)
	if nombre == "" {
		return 0, fmt.Errorf("%w: el grupo necesita un nombre", ErrValidacion)
	}
	if utf8.RuneCountInString(nombre) > 50 {
		return 0, fmt.Errorf("%w: el nombre puede tener hasta 50 letras", ErrValidacion)
	}
	return s.q.CrearGrupo(ctx, db.CrearGrupoParams{Nombre: nombre, Dni: dni})
}

// AgregarMiembro suma a alguien a un grupo.
func (s *Service) AgregarMiembro(ctx context.Context, idGrupo, dni int32) error {
	err := s.q.AgregarMiembro(ctx, db.AgregarMiembroParams{DniUsuario: dni, IDGrupo: idGrupo})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503": // clave foránea: ese DNI no está en usuario
			return fmt.Errorf("%w: no hay ningún usuario con ese DNI", ErrValidacion)
		case "23505": // clave primaria repetida: ya es miembro
			return fmt.Errorf("%w: esa persona ya está en el grupo", ErrValidacion)
		}
	}
	return err
}

// SalirDeGrupo saca al usuario del grupo, y borra el grupo si era el último.
func (s *Service) SalirDeGrupo(ctx context.Context, idGrupo, dni int32) error {
	err := s.q.SalirDeGrupo(ctx, db.SalirDeGrupoParams{DniUsuario: dni, IDGrupo: idGrupo})
	if err != nil {
		return err
	}
	return s.q.BorrarGrupoVacio(ctx, idGrupo)
}
