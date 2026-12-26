package demo

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dni = 22222

func conectar(t *testing.T) *pgxpool.Pool {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("falta DATABASE_URL: corré los tests con make demo")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func leerDinero(t *testing.T, pool *pgxpool.Pool) float64 {
	var dinero float64
	err := pool.QueryRow(context.Background(),
		"SELECT dinero::float8 FROM usuario WHERE dni = $1", dni).Scan(&dinero)
	if err != nil {
		t.Fatal(err)
	}
	return dinero
}

func gastoIngenuo(ctx context.Context, pool *pgxpool.Pool, monto float64) error {
	var dinero float64
	err := pool.QueryRow(ctx,
		"SELECT dinero::float8 FROM usuario WHERE dni = $1", dni).Scan(&dinero)
	if err != nil {
		return err
	}
	nuevo := dinero - monto
	_, err = pool.Exec(ctx, "UPDATE usuario SET dinero = $1 WHERE dni = $2", nuevo, dni)
	return err
}

func gastoAtomico(ctx context.Context, pool *pgxpool.Pool, monto float64) error {
	_, err := pool.Exec(ctx, "UPDATE usuario SET dinero = dinero - $1 WHERE dni = $2", monto, dni)
	return err
}

func gastoForUpdate(ctx context.Context, pool *pgxpool.Pool, monto float64) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var dinero float64
	err = tx.QueryRow(ctx,
		"SELECT dinero::float8 FROM usuario WHERE dni = $1 FOR UPDATE", dni).Scan(&dinero)
	if err != nil {
		return err
	}
	nuevo := dinero - monto
	_, err = tx.Exec(ctx, "UPDATE usuario SET dinero = $1 WHERE dni = $2", nuevo, dni)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func probarConcurrencia(t *testing.T, gasto func(context.Context, *pgxpool.Pool, float64) error) float64 {
	pool := conectar(t)
	ctx := context.Background()

	inicial := leerDinero(t, pool)
	t.Cleanup(func() {
		pool.Exec(ctx, "UPDATE usuario SET dinero = $1 WHERE dni = $2", inicial, dni)
	})

	const cantidad = 50
	const monto = 100.0

	var wg sync.WaitGroup
	for i := 0; i < cantidad; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := gasto(ctx, pool, monto); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	final := leerDinero(t, pool)
	esperado := inicial - cantidad*monto
	t.Logf("inicial %.2f | esperado %.2f | final %.2f | perdido %.2f",
		inicial, esperado, final, final-esperado)
	return final - esperado
}

func TestGastoIngenuo(t *testing.T) {
	if perdido := probarConcurrencia(t, gastoIngenuo); perdido == 0 {
		t.Log("esta vez no hubo choque entre goroutines")
	}
}

func TestGastoAtomico(t *testing.T) {
	if perdido := probarConcurrencia(t, gastoAtomico); perdido != 0 {
		t.Errorf("se perdieron %.2f", perdido)
	}
}

func TestGastoForUpdate(t *testing.T) {
	if perdido := probarConcurrencia(t, gastoForUpdate); perdido != 0 {
		t.Errorf("se perdieron %.2f", perdido)
	}
}
