package web_test

// Tests de seguridad: cada test se hace pasar por alguien que intenta algo que no debería
// poder hacer, y verifica que la app lo frene.
//
// Usan la base local con los datos del seed (Juan 22222 y Ana 11111, contraseña 1234).
// Se corren con: make test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vBerthe21/appGastos/internal/db"
	"github.com/vBerthe21/appGastos/internal/service"
	"github.com/vBerthe21/appGastos/internal/web"
)

const (
	juan    = 22222
	ana     = 11111
	secreto = "secreto-de-los-tests"
)

// app arma la app entera (las mismas rutas que en producción) sin levantar un servidor.
func app(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("falta DATABASE_URL: corré los tests con make test")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return web.Rutas(service.New(db.New(pool)), secreto), pool
}

// pedir manda un pedido a la app y devuelve la respuesta. cookie puede ir vacía.
func pedir(rutas http.Handler, metodo, ruta, cookie string, form url.Values) *http.Response {
	var cuerpo *strings.Reader
	if form != nil {
		cuerpo = strings.NewReader(form.Encode())
	} else {
		cuerpo = strings.NewReader("")
	}
	r := httptest.NewRequest(metodo, ruta, cuerpo)
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: "sesion", Value: cookie})
	}
	w := httptest.NewRecorder()
	rutas.ServeHTTP(w, r)
	return w.Result()
}

// entrar hace login y devuelve el valor de la cookie de sesión.
func entrar(t *testing.T, rutas http.Handler, dni, clave string) string {
	t.Helper()
	res := pedir(rutas, "POST", "/login", "", url.Values{"dni": {dni}, "clave": {clave}})
	for _, c := range res.Cookies() {
		if c.Name == "sesion" {
			return c.Value
		}
	}
	t.Fatalf("el login de %s no devolvió cookie de sesión (código %d)", dni, res.StatusCode)
	return ""
}

func TestSinSesionVaAlLogin(t *testing.T) {
	rutas, _ := app(t)
	for _, ruta := range []string{"/", "/historial", "/grupos", "/ajustes", "/cargar"} {
		res := pedir(rutas, "GET", ruta, "", nil)
		if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login" {
			t.Errorf("GET %s sin sesión: esperaba redirección a /login, vino %d %q", ruta, res.StatusCode, res.Header.Get("Location"))
		}
	}
}

func TestSesionInventadaVaAlLogin(t *testing.T) {
	rutas, _ := app(t)
	res := pedir(rutas, "GET", "/historial", "token-inventado-1234", nil)
	if res.Header.Get("Location") != "/login" {
		t.Errorf("con una cookie inventada esperaba ir a /login, vino %d", res.StatusCode)
	}
}

func TestClaveIncorrectaNoDaSesion(t *testing.T) {
	rutas, _ := app(t)
	res := pedir(rutas, "POST", "/login", "", url.Values{"dni": {"22222"}, "clave": {"9999"}})
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("esperaba 401 con clave incorrecta, vino %d", res.StatusCode)
	}
	for _, c := range res.Cookies() {
		if c.Name == "sesion" {
			t.Error("con clave incorrecta no tendría que devolver cookie de sesión")
		}
	}
}

func TestCookieDeSesionProtegida(t *testing.T) {
	rutas, _ := app(t)
	res := pedir(rutas, "POST", "/login", "", url.Values{"dni": {"22222"}, "clave": {"1234"}})
	for _, c := range res.Cookies() {
		if c.Name != "sesion" {
			continue
		}
		if !c.HttpOnly {
			t.Error("la cookie de sesión tiene que ser HttpOnly (que JavaScript no la pueda leer)")
		}
		if c.SameSite != http.SameSiteLaxMode {
			t.Error("la cookie de sesión tiene que ser SameSite=Lax")
		}
		return
	}
	t.Fatal("el login correcto no devolvió cookie de sesión")
}

func TestNoVerNiBorrarMovimientoAjeno(t *testing.T) {
	rutas, pool := app(t)
	ctx := context.Background()

	// Un movimiento de Ana
	var id int
	err := pool.QueryRow(ctx, "SELECT id FROM transaccion WHERE dni_usuario = $1 LIMIT 1", ana).Scan(&id)
	if err != nil {
		t.Fatal("no encontré movimientos de Ana: ¿cargaste el seed?", err)
	}
	ruta := "/movimientos/" + strconv.Itoa(id)
	cookieJuan := entrar(t, rutas, "22222", "1234")

	if res := pedir(rutas, "GET", ruta, cookieJuan, nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("Juan pidió un movimiento de Ana: esperaba 404, vino %d", res.StatusCode)
	}
	pedir(rutas, "DELETE", ruta, cookieJuan, nil)
	pedir(rutas, "PUT", ruta, cookieJuan, url.Values{"tipo": {"G"}, "monto": {"1"}, "fecha": {"2026-01-01"}, "descripcion": {"hackeado"}})

	var dueño int
	var desc string
	err = pool.QueryRow(ctx, "SELECT dni_usuario, COALESCE(descripcion, '') FROM transaccion WHERE id = $1", id).Scan(&dueño, &desc)
	if err != nil {
		t.Fatal("Juan pudo borrar un movimiento de Ana:", err)
	}
	if dueño != ana || desc == "hackeado" {
		t.Error("Juan pudo editar un movimiento de Ana")
	}
}

// grupoDePrueba crea un grupo con Ana de admin y los dos como miembros, y lo borra al terminar.
func grupoDePrueba(t *testing.T, pool *pgxpool.Pool, miembros ...int) int {
	t.Helper()
	ctx := context.Background()
	var id int
	err := pool.QueryRow(ctx, "INSERT INTO grupo (nombre, dni_admin) VALUES ('Test seguridad', $1) RETURNING id", ana).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	for _, dni := range miembros {
		if _, err := pool.Exec(ctx, "INSERT INTO pertenece (dni_usuario, id_grupo) VALUES ($1, $2)", dni, id); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM grupo WHERE id = $1", id) })
	return id
}

func esMiembro(t *testing.T, pool *pgxpool.Pool, grupo, dni int) bool {
	t.Helper()
	var existe bool
	err := pool.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM pertenece WHERE id_grupo = $1 AND dni_usuario = $2)", grupo, dni).Scan(&existe)
	if err != nil {
		t.Fatal(err)
	}
	return existe
}

func TestNoQuitarMiembroSinSerAdmin(t *testing.T) {
	rutas, pool := app(t)
	grupo := grupoDePrueba(t, pool, ana, juan) // Ana es la admin
	cookieJuan := entrar(t, rutas, "22222", "1234")

	pedir(rutas, "POST", "/grupos/"+strconv.Itoa(grupo)+"/miembros/"+strconv.Itoa(ana)+"/quitar", cookieJuan, nil)
	if !esMiembro(t, pool, grupo, ana) {
		t.Error("Juan (que no es admin) pudo quitar a Ana del grupo")
	}
}

func TestNoVerGrupoAjeno(t *testing.T) {
	rutas, pool := app(t)
	grupo := grupoDePrueba(t, pool, ana) // Juan no está
	cookieJuan := entrar(t, rutas, "22222", "1234")

	if res := pedir(rutas, "GET", "/grupos/"+strconv.Itoa(grupo), cookieJuan, nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("Juan pidió un grupo donde no está: esperaba 404, vino %d", res.StatusCode)
	}
	pedir(rutas, "POST", "/grupos/"+strconv.Itoa(grupo)+"/miembros", cookieJuan, url.Values{"dni": {"33333"}})
	var invitaciones int
	pool.QueryRow(context.Background(), "SELECT count(*) FROM invitacion WHERE id_grupo = $1", grupo).Scan(&invitaciones)
	if invitaciones != 0 {
		t.Error("Juan pudo invitar gente a un grupo donde no está")
	}
}

func TestNoAceptarInvitacionQueNoExiste(t *testing.T) {
	rutas, pool := app(t)
	grupo := grupoDePrueba(t, pool, ana) // Juan no está ni fue invitado
	cookieJuan := entrar(t, rutas, "22222", "1234")

	pedir(rutas, "POST", "/invitaciones/"+strconv.Itoa(grupo)+"/aceptar", cookieJuan, nil)
	if esMiembro(t, pool, grupo, juan) {
		t.Error("Juan entró a un grupo aceptando una invitación que no existía")
	}
}

func TestTelegramSinSecreto(t *testing.T) {
	rutas, _ := app(t)
	cuerpo := `{"message":{"chat":{"id":111},"text":"saldo"}}`
	for _, encabezado := range []string{"", "otro-secreto"} {
		r := httptest.NewRequest("POST", "/telegram", strings.NewReader(cuerpo))
		if encabezado != "" {
			r.Header.Set("X-Telegram-Bot-Api-Secret-Token", encabezado)
		}
		w := httptest.NewRecorder()
		rutas.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("webhook con secreto %q: esperaba 401, vino %d", encabezado, w.Code)
		}
	}
}

func TestHTMLSeEscapa(t *testing.T) {
	rutas, pool := app(t)
	cookieJuan := entrar(t, rutas, "22222", "1234")
	malicioso := `<script>alert("hola")</script>`

	res := pedir(rutas, "POST", "/cargar", cookieJuan, url.Values{
		"tipo": {"G"}, "monto": {"1"}, "fecha": {"2026-01-01"}, "grupo": {""}, "descripcion": {malicioso},
	})
	res.Body.Close()
	t.Cleanup(func() {
		pool.Exec(context.Background(), "DELETE FROM transaccion WHERE dni_usuario = $1 AND descripcion ILIKE '%alert%'", juan)
	})

	res = pedir(rutas, "GET", "/historial", cookieJuan, nil)
	html, _ := io.ReadAll(res.Body)
	if strings.Contains(string(html), "<script>alert") {
		t.Error("la descripción se mostró como HTML: un usuario podría meter JavaScript en la página de otro")
	}
}

func TestLoginSeBloqueaTrasCincoFallas(t *testing.T) {
	rutas, _ := app(t)
	for i := 1; i <= 5; i++ {
		res := pedir(rutas, "POST", "/login", "", url.Values{"dni": {"22222"}, "clave": {"mal" + strconv.Itoa(i)}})
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("intento %d: esperaba 401, vino %d", i, res.StatusCode)
		}
	}
	// Al sexto, aunque ponga la contraseña correcta, no entra: así nadie puede seguir probando.
	res := pedir(rutas, "POST", "/login", "", url.Values{"dni": {"22222"}, "clave": {"1234"}})
	if res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("después de 5 fallas esperaba 429, vino %d", res.StatusCode)
	}
	for _, c := range res.Cookies() {
		if c.Name == "sesion" {
			t.Error("bloqueado no tendría que recibir cookie de sesión")
		}
	}
	// Otro DNI no se ve afectado.
	entrar(t, rutas, "11111", "1234")
}

func TestClaveCortaNoSeAcepta(t *testing.T) {
	rutas, pool := app(t)

	// Registrarse con 7 caracteres: no crea la cuenta.
	res := pedir(rutas, "POST", "/registro", "", url.Values{"dni": {"900999"}, "nombre": {"Corta"}, "apellido": {"Clave"}, "clave": {"1234567"}})
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM usuario WHERE dni = 900999") })
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("registro con clave de 7: esperaba 400, vino %d", res.StatusCode)
	}
	var existe bool
	pool.QueryRow(context.Background(), "SELECT EXISTS (SELECT 1 FROM usuario WHERE dni = 900999)").Scan(&existe)
	if existe {
		t.Error("se creó una cuenta con una contraseña de 7 caracteres")
	}

	// Cambiar a una de 7: la contraseña vieja tiene que seguir sirviendo.
	cookie := entrar(t, rutas, "22222", "1234")
	pedir(rutas, "POST", "/ajustes/clave", cookie, url.Values{"actual": {"1234"}, "nueva": {"1234567"}})
	entrar(t, rutas, "22222", "1234")
}
