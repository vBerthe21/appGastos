package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"

	"github.com/vBerthe21/appGastos/internal/db"
)

const duracionSesion = 30 * 24 * time.Hour // 30 días

var ErrCredenciales = errors.New("dni o contraseña incorrectos")

// IniciarSesion revisa la contraseña y, si es correcta, crea una sesión y devuelve su token.
func (s *Service) IniciarSesion(ctx context.Context, dni int32, clave string) (string, error) {
	hash, err := s.q.ObtenerClave(ctx, dni)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrCredenciales // el DNI no existe: mismo error que contraseña mal
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(clave)) != nil {
		return "", ErrCredenciales
	}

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
