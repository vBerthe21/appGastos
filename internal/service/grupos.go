package service

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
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

// SalirDeGrupo saca al usuario del grupo, le pasa el rol de admin a otro si hacía falta,
// y borra el grupo si era el último.
func (s *Service) SalirDeGrupo(ctx context.Context, idGrupo, dni int32) error {
	err := s.q.SalirDeGrupo(ctx, db.SalirDeGrupoParams{DniUsuario: dni, IDGrupo: idGrupo})
	if err != nil {
		return err
	}
	err = s.q.PasarAdmin(ctx, db.PasarAdminParams{Grupo: idGrupo, Saliente: dni})
	if err != nil {
		return err
	}
	return s.q.BorrarGrupoVacio(ctx, idGrupo)
}

// Invitacion es una invitación pendiente, para mostrarle al invitado.
type Invitacion struct {
	IDGrupo  int32
	Grupo    string
	Nombre   string // quién invitó
	Apellido string
}

func (s *Service) Invitar(ctx context.Context, grupo, invita, invitado int32) error {
	n, err := s.q.Invitar(ctx, db.InvitarParams{Grupo: grupo, Invitado: invitado, Invita: invita})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return fmt.Errorf("%w: no hay ningún usuario con ese DNI", ErrValidacion)
		case "23505":
			return fmt.Errorf("%w: ya invitaste a esa persona", ErrValidacion)
		}
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: esa persona ya está en el grupo", ErrValidacion)
	}
	return nil
}

func (s *Service) InvitacionesPendientes(ctx context.Context, dni int32) ([]Invitacion, error) {
	filas, err := s.q.InvitacionesPendientes(ctx, dni)
	if err != nil {
		return nil, err
	}
	invs := make([]Invitacion, len(filas))
	for i, f := range filas {
		invs[i] = Invitacion{IDGrupo: f.IDGrupo, Grupo: f.Grupo, Nombre: f.Nombre, Apellido: f.Apellido}
	}
	return invs, nil
}

func (s *Service) AceptarInvitacion(ctx context.Context, grupo, dni int32) error {
	_, err := s.q.AceptarInvitacion(ctx, db.AceptarInvitacionParams{Grupo: grupo, Dni: dni})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoExiste
	}
	return err
}

func (s *Service) RechazarInvitacion(ctx context.Context, grupo, dni int32) error {
	return s.q.RechazarInvitacion(ctx, db.RechazarInvitacionParams{IDGrupo: grupo, DniInvitado: dni})
}

func (s *Service) AdminDeGrupo(ctx context.Context, idGrupo int32) (int32, error) {
	return s.q.AdminDeGrupo(ctx, idGrupo)
}

func (s *Service) QuitarMiembro(ctx context.Context, idGrupo, admin, miembro int32) error {
	n, err := s.q.QuitarMiembro(ctx, db.QuitarMiembroParams{Grupo: idGrupo, Admin: admin, Miembro: miembro})
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: no podés quitar a esa persona", ErrValidacion)
	}
	return nil
}
