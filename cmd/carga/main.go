// carga simula muchos usuarios usando la app al mismo tiempo y después verifica
// que la plata de cada uno siga cuadrando con sus movimientos.
//
// Uso (con la base local y la app corriendo con make run, en otra terminal):
//
//	make carga
//	go run ./cmd/carga -usuarios 100 -paralelo 8 -gastos 20
//
// NUNCA lo corras contra producción: te gasta las horas gratis de Render y Neon.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	dniBase = 900000 // los usuarios de prueba van del 900001 en adelante
	clave   = "carga1234"
)

func main() {
	app := flag.String("app", "http://localhost:8080", "dirección de la app")
	usuarios := flag.Int("usuarios", 50, "cuántos usuarios simular")
	paralelo := flag.Int("paralelo", 4, "pedidos a la vez de cada usuario (prueba el trigger de dinero)")
	gastos := flag.Int("gastos", 25, "gastos que carga cada pedido en paralelo")
	flag.Parse()

	if strings.Contains(*app, "onrender.com") {
		log.Fatal("no: esto es para la app local, no para producción")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	ctx := context.Background()

	// 1. Crear los usuarios de prueba directo en la base (registrarlos por la web tarda por bcrypt).
	hash, _ := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.DefaultCost)
	limpiar(ctx, pool)
	for i := 1; i <= *usuarios; i++ {
		_, err := pool.Exec(ctx,
			"INSERT INTO usuario (dni, nombre, apellido, clave_hash) VALUES ($1, 'Carga', $2, $3)",
			dniBase+i, fmt.Sprint(i), string(hash))
		if err != nil {
			log.Fatal(err)
		}
	}
	defer limpiar(ctx, pool)

	// 2. Cada usuario entra por /login, como lo haría alguien de verdad.
	cliente := &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{MaxIdleConnsPerHost: *usuarios * *paralelo},
	}
	cookies := make([]string, *usuarios)
	for i := range cookies {
		res, err := cliente.PostForm(*app+"/login", url.Values{"dni": {fmt.Sprint(dniBase + i + 1)}, "clave": {clave}})
		if err != nil {
			log.Fatal("¿está corriendo la app? ", err)
		}
		res.Body.Close()
		for _, c := range res.Cookies() {
			if c.Name == "sesion" {
				cookies[i] = c.Value
			}
		}
		if cookies[i] == "" {
			log.Fatalf("el usuario %d no pudo entrar (código %d)", dniBase+i+1, res.StatusCode)
		}
	}

	// 3. Todos cargan gastos a la vez. Cada usuario tiene varios pedidos en paralelo,
	//    así que el trigger de dinero recibe muchas actualizaciones de la misma fila juntas.
	total := *usuarios * *paralelo * *gastos
	fmt.Printf("Simulando %d usuarios, %d pedidos a la vez cada uno: %d gastos en total...\n", *usuarios, *paralelo, total)

	var mu sync.Mutex
	var tiempos []time.Duration
	errores := 0
	var wg sync.WaitGroup
	inicio := time.Now()
	for u := 0; u < *usuarios; u++ {
		for p := 0; p < *paralelo; p++ {
			wg.Add(1)
			go func(cookie string) {
				defer wg.Done()
				for g := 0; g < *gastos; g++ {
					form := url.Values{"tipo": {"G"}, "monto": {"100"}, "fecha": {time.Now().Format("2006-01-02")}, "grupo": {""}, "descripcion": {"prueba de carga"}}
					req, _ := http.NewRequest("POST", *app+"/cargar", strings.NewReader(form.Encode()))
					req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					req.AddCookie(&http.Cookie{Name: "sesion", Value: cookie})

					t0 := time.Now()
					res, err := cliente.Do(req)
					d := time.Since(t0)
					ok := err == nil && res.StatusCode == 200
					if err == nil {
						cuerpo, _ := io.ReadAll(res.Body)
						res.Body.Close()
						ok = ok && strings.Contains(string(cuerpo), "Guardado") // el formulario responde 200 aunque falle
					}
					mu.Lock()
					tiempos = append(tiempos, d)
					if !ok {
						errores++
					}
					mu.Unlock()
				}
			}(cookies[u])
		}
	}
	wg.Wait()
	duracion := time.Since(inicio)

	// 4. Resultados de velocidad.
	slices.Sort(tiempos)
	pct := func(p float64) time.Duration { return tiempos[int(float64(len(tiempos)-1)*p)] }
	fmt.Printf("\nTerminó en %.1f s: %.0f pedidos por segundo\n", duracion.Seconds(), float64(total)/duracion.Seconds())
	fmt.Printf("Tiempo de respuesta: la mitad tardó menos de %v, el 95%% menos de %v, el más lento %v\n",
		pct(0.50).Round(time.Millisecond), pct(0.95).Round(time.Millisecond), tiempos[len(tiempos)-1].Round(time.Millisecond))
	fmt.Printf("Pedidos fallidos: %d de %d\n", errores, total)

	// 5. Lo importante: ¿la plata cuadra? Mismo chequeo que make control.
	var descuadrados, movs int
	err = pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE u.dinero <> COALESCE(t.calculado, 0)),
			COALESCE(sum(t.cantidad), 0)
		FROM usuario u
		LEFT JOIN (
			SELECT dni_usuario, sum(CASE WHEN tipo = 'I' THEN monto ELSE -monto END) AS calculado, count(*) AS cantidad
			FROM transaccion GROUP BY dni_usuario
		) t ON t.dni_usuario = u.dni
		WHERE u.dni > $1`, dniBase).Scan(&descuadrados, &movs)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nMovimientos guardados: %d (esperados %d)\n", movs, total-errores)
	if descuadrados == 0 && movs == total-errores {
		fmt.Println("✓ La plata de todos los usuarios cuadra con sus movimientos: no se perdió ninguna actualización.")
	} else {
		fmt.Printf("✗ %d usuarios con la plata descuadrada\n", descuadrados)
		os.Exit(1)
	}
}

// limpiar borra los usuarios de prueba (sus movimientos y sesiones se borran en cascada).
func limpiar(ctx context.Context, pool *pgxpool.Pool) {
	pool.Exec(ctx, "DELETE FROM usuario WHERE dni > $1", dniBase)
}
