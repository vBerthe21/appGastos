package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vBerthe21/appGastos/internal/db"
)

const duracionCodigo = 10 * time.Minute

// Sin 0/O ni 1/I/L, para que no se confundan al leerlos.
const letrasCodigo = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func nuevoCodigo() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = letrasCodigo[int(b[i])%len(letrasCodigo)]
	}
	return string(b), nil
}

func (s *Service) GenerarCodigoTelegram(ctx context.Context, dni int32) (string, error) {
	codigo, err := nuevoCodigo()
	if err != nil {
		return "", err
	}
	err = s.q.CrearVinculo(ctx, db.CrearVinculoParams{
		Codigo: codigo,
		Dni:    dni,
		Vence:  pgtype.Timestamptz{Time: time.Now().Add(duracionCodigo), Valid: true},
	})
	return codigo, err
}

func (s *Service) VincularTelegram(ctx context.Context, chat int64, codigo string) error {
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	dni, err := s.q.UsarVinculo(ctx, codigo)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: el código no existe o ya venció", ErrValidacion)
	}
	if err != nil {
		return err
	}
	err = s.q.VincularTelegram(ctx, db.VincularTelegramParams{Chat: chat, Dni: dni})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w: este chat ya está vinculado a otra cuenta", ErrValidacion)
	}
	return err
}

func (s *Service) DesvincularTelegram(ctx context.Context, dni int32) error {
	return s.q.DesvincularTelegram(ctx, dni)
}

func (s *Service) TelegramVinculado(ctx context.Context, dni int32) (bool, error) {
	return s.q.TelegramVinculado(ctx, dni)
}

func (s *Service) DniDeChat(ctx context.Context, chat int64) (int32, error) {
	dni, err := s.q.UsuarioDeChat(ctx, chat)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoExiste
	}
	return dni, err
}
