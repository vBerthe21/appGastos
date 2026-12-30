package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"

	"github.com/vBerthe21/appGastos/internal/db"
)

const duracionSesion = 30 * 24 * time.Hour // 30 días

var ErrCredenciales = errors.New("dni o contraseña incorrectos")

// IniciarSesion revisa la contraseña y, si es correcta, crea una sesión y devuelve su token.
func (s *Service) IniciarSesion(ctx context.Context, dni int32, clave string) (string, error) {
	if s.intentos.bloqueado(dni) { // se revisa antes que la contraseña: bloqueado, ni la mira
		return "", ErrDemasiadosIntentos
	}
	hash, err := s.q.ObtenerClave(ctx, dni)
	if errors.Is(err, pgx.ErrNoRows) {
		s.intentos.fallo(dni) // también cuenta: así no se distingue un DNI que existe de uno que no
		return "", ErrCredenciales // el DNI no existe: mismo error que contraseña mal
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(clave)) != nil {
		s.intentos.fallo(dni)
		return "", ErrCredenciales
	}
	s.intentos.acerto(dni)

	token, err := nuevoToken()
	if err != nil {
		return "", err
	}
	err = s.q.CrearSesion(ctx, db.CrearSesionParams{
		Token: token,
		Dni:   dni,
		Vence: pgtype.Timestamptz{Time: time.Now().Add(duracionSesion), Valid: true},
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// nuevoToken: 32 bytes al azar escritos en hexadecimal (64 caracteres).
func nuevoToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// UsuarioDeSesion devuelve el DNI dueño del token, o ErrNoExiste si no hay sesión válida.
func (s *Service) UsuarioDeSesion(ctx context.Context, token string) (int32, error) {
	dni, err := s.q.UsuarioDeSesion(ctx, token)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoExiste
	}
	return dni, err
}

// CerrarSesion borra la sesión: el token deja de servir.
func (s *Service) CerrarSesion(ctx context.Context, token string) error {
	return s.q.BorrarSesion(ctx, token)
}

// Registrar crea un usuario nuevo con la contraseña hasheada.
func (s *Service) Registrar(ctx context.Context, dni int32, nombre, apellido, clave string) error {
	nombre = primeraMayuscula(nombre)
	apellido = primeraMayuscula(apellido)
	if dni <= 0 {
		return fmt.Errorf("%w: el DNI no es válido", ErrValidacion)
	}
	if nombre == "" || apellido == "" {
		return fmt.Errorf("%w: completá nombre y apellido", ErrValidacion)
	}
	if err := claveValida(clave); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	err = s.q.CrearUsuario(ctx, db.CrearUsuarioParams{
		Dni: dni, Nombre: nombre, Apellido: apellido, ClaveHash: string(hash),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // clave primaria repetida
		return fmt.Errorf("%w: ya hay un usuario con ese DNI", ErrValidacion)
	}
	return err
}

func (s *Service) CambiarClave(ctx context.Context, dni int32, actual, nueva string) error {
	hash, err := s.q.ObtenerClave(ctx, dni)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(actual)) != nil {
		return fmt.Errorf("%w: la contraseña actual no es correcta", ErrValidacion)
	}
	if err := claveValida(nueva); err != nil {
		return err
	}
	nuevoHash, err := bcrypt.GenerateFromPassword([]byte(nueva), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.q.CambiarClave(ctx, db.CambiarClaveParams{Dni: dni, ClaveHash: string(nuevoHash)})
}

// claveValida es la misma regla para registrarse y para cambiar la contraseña.
// El máximo es porque bcrypt no acepta más de 72 bytes.
func claveValida(clave string) error {
	if utf8.RuneCountInString(clave) < 8 {
		return fmt.Errorf("%w: la contraseña tiene que tener al menos 8 caracteres", ErrValidacion)
	}
	if len(clave) > 72 {
		return fmt.Errorf("%w: la contraseña puede tener hasta 72 caracteres", ErrValidacion)
	}
	return nil
}
