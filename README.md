# App de gastos

Una app para anotar gastos personales y compartidos. Cada uno ve su plata disponible, su piso y su tope, y los que comparten un grupo (la casa, un viaje) ven además los gastos del grupo.

**Probala:** https://appgastos-tz7x.onrender.com (podés crear una cuenta con cualquier DNI).

Hecha con **Go, PostgreSQL, sqlc, templ y HTMX**. Desplegada en Render con la base en Neon, instalable como app en el celular (PWA y APK para Android).

| Inicio | Historial | Grupo |
| --- | --- | --- |
| ![Inicio](docs/capturas/inicio.png) | ![Historial](docs/capturas/historial.png) | ![Grupo](docs/capturas/grupo.png) |

| Cargar un gasto | Ajustes (piso y tope) | Modo oscuro |
| --- | --- | --- |
| ![Cargar](docs/capturas/cargar.png) | ![Ajustes](docs/capturas/ajustes.png) | ![Modo oscuro](docs/capturas/oscuro.png) |

![Versión de escritorio](docs/capturas/escritorio.png)

## Qué hace

- **Cuenta con DNI y contraseña.** Registro, login y sesión de 30 días.
- **Plata disponible.** Los ingresos la suben y los gastos la bajan. La actualiza un trigger de Postgres, así que nunca se desincroniza.
- **Movimientos.** Cargar, editar y borrar gastos e ingresos, personales o de un grupo. Historial agrupado por mes con filtro por tipo.
- **Grupos.** Crear un grupo, invitar gente por DNI (la invitación se acepta o se rechaza) y salir. Quien crea el grupo es el admin y puede quitar miembros. Un gasto del grupo lo ven todos los miembros.
- **Piso.** Un mínimo de plata que querés conservar. Avisa cuando te acercás y cuando lo pasás.
- **Tope.** Cuánto querés gastar como máximo entre dos fechas. Avisa al 80% y cuando lo pasás.
- **Bot de Telegram.** Cargar gastos e ingresos, ver el saldo y los últimos movimientos desde un chat (`gasto 1.500 super`).
- **Cambiar contraseña** desde Ajustes.
- **Celular.** Se instala como app (PWA en Android y iPhone, APK en Android), con pantalla propia cuando no hay internet.
- **Modo claro y oscuro**, y diseño adaptado a escritorio con barra lateral.

## Stack y por qué

| Pieza | Para qué | Por qué esta |
| --- | --- | --- |
| Go (`net/http`) | Servidor web | Sin framework: el router de la librería estándar alcanza y se entiende todo lo que pasa. |
| PostgreSQL | Base de datos | Triggers, vistas y CTEs dejan las reglas importantes en la base, no en el código. |
| sqlc | Consultas | Escribo SQL y genera Go tipado. Si la consulta está mal, no compila. |
| templ | Vistas HTML | Plantillas que compilan a Go, con tipos. |
| HTMX | Interacción | Formularios y edición en el lugar sin escribir JavaScript ni armar una API JSON. |
| Render + Neon | Deploy | Planes gratis. Cada `git push` despliega solo. |

## Cómo correrlo

Hace falta Docker, Go, sqlc y templ. Desde la carpeta del proyecto:

```
cp .env.example .env   # y completá los valores
make db                # levanta Postgres y espera a que esté listo
make seed              # carga los datos de prueba
make run               # arranca el servidor en localhost:8080
```

Usuarios de prueba (solo en local, los carga el seed): DNI `22222` y `11111`, contraseña `1234`.

| Comando | Qué hace |
| --- | --- |
| `make db` | Levanta el contenedor de Postgres y espera a que esté sano. |
| `make db-down` | Apaga el contenedor (los datos quedan). |
| `make db-reset` | Borra la base y la crea de cero con `db/schema.sql`. |
| `make seed` | Carga `db/seed.sql`. |
| `make psql` | Abre una consola de Postgres. |
| `make control` | Compara el dinero guardado de cada usuario con el calculado a partir de sus transacciones. |
| `make sqlc` | Regenera el código Go de las consultas. |
| `make run` | Arranca el servidor. |
| `make demo` | Corre la demo de concurrencia (ver más abajo). |
| `make test` | Corre los tests de seguridad (ver [Tests](#tests)). |
| `make carga` | Corre la prueba de carga contra la app local. |

Si cambiás un `.templ`, regenerá con `templ generate`.

## Estructura

```
cmd/app/            main.go: arranque
cmd/carga/          prueba de carga
db/schema.sql       tablas, triggers y vistas
db/queries/         consultas SQL que lee sqlc
internal/db/        código generado por sqlc
internal/service/   reglas de negocio y validaciones
internal/web/       rutas, handlers, middleware de sesión, bot y tests de seguridad
internal/web/vistas componentes templ
internal/web/static CSS, HTMX, íconos, manifest y service worker
internal/demo/      demo de concurrencia
```

---

## Decisiones de diseño

### Usuario y Cuenta: ¿quién tiene el monto?

Entendiendo Cuenta como la cuenta que uno tiene en el banco, quizás no cabe en este diagrama. Pero lo pensé porque el tope y el piso, ¿son del usuario?

- Es un tema de si un usuario puede tener su dinero en varias cuentas, por ejemplo, efectivo, Cuenta DNI, Mercado Pago, otros bancos. En general sí, pero por simplicidad del proyecto vamos a decir que no, para que no escale tanto.

### Dinero: ¿se guarda como atributo o se calcula en base a las transacciones?

- Siempre en un primer momento la cuenta va a tener $0. Cuando creo la cuenta en la app, tengo $0, y el dinero se va a modificar cuando yo cargue una transacción. En el momento en que creo la cuenta nunca aparezco con un dinero ya cargado.
- **Decisión:** se guarda como atributo en Usuario. Con muchas transacciones, sumarlas todas cada vez que se necesita el dinero es caro. El costo es que cada transacción nueva tiene que actualizar el dinero en la misma operación, y si llegan dos a la vez aparece la race condition. Eso lo resuelve el trigger de dinero (ver [Concurrencia](#concurrencia)).

### Transacciones en grupos

- Para poder anotar un gasto en un grupo, la persona tiene que estar en ese grupo. Lo controla el trigger `fn_revisar_grupo`: si el usuario no pertenece al grupo, la transacción se rechaza.
- Si alguien sale de un grupo, sus gastos siguen siendo del grupo. Si el último miembro sale, el grupo se borra y sus gastos pasan a ser personales (`ON DELETE SET NULL`).

### Invitaciones y admin

- Invitar no agrega: guarda una fila en `invitacion` (clave primaria `(id_grupo, dni_invitado)`, así no se invita dos veces). Es un `INSERT ... SELECT ... WHERE NOT EXISTS`, que no inserta nada si la persona ya es miembro.
- Aceptar es un CTE que borra la invitación e inserta en `pertenece` en una sola sentencia. Si la invitación ya no existe, no inserta nada.
- Quien crea el grupo queda en `grupo.dni_admin`. Quitar a alguien es un `DELETE ... USING grupo` que solo borra si quien lo pide es el admin y el quitado no lo es: el permiso lo chequea la base en la misma sentencia. Si el admin sale, el rol pasa al miembro que queda con DNI más bajo.

### Crear un grupo en una sola sentencia

Crear un grupo son dos inserts: el grupo y la pertenencia del que lo crea. Si el segundo fallara, quedaría un grupo sin nadie. Por eso es una sola sentencia con un CTE que modifica datos:

```sql
WITH nuevo AS (
  INSERT INTO grupo (nombre) VALUES ($1) RETURNING id
)
INSERT INTO pertenece (dni_usuario, id_grupo)
SELECT $2, id FROM nuevo
RETURNING id_grupo;
```

Una sentencia es atómica: entran las dos filas o ninguna.

Al salir de un grupo pasa lo contrario: borrar la pertenencia y, si quedó vacío, borrar el grupo, son dos consultas separadas. Todas las partes de una misma sentencia ven la misma foto de la base, así que en una sola, el chequeo de "¿quedó vacío?" todavía vería al miembro que se está borrando.

### Tope y piso

Van en Usuario porque son atributos del usuario.

- **Tope:** representa cuánto permite gastar en un intervalo de tiempo. Es temporal.
- **Piso:** representa hasta dónde tiene permitido llegar con su dinero, pero no es algo absoluto, sino un aviso de que se está acercando a un mínimo. No es temporal: sirve como una marca de que quiero tener X cantidad de dinero, y sobrepasarlo es a riesgo del usuario.

Ejemplo: tengo dinero en efectivo, Mercado Pago y Cuenta DNI, y gracias a la app sé que tengo $200.000. Mi piso es de $100.000. Puedo hacer un gasto de $120.000, pero la app me avisa que voy a tener menos dinero del que quiero tener. No bloquea el gasto, es un aviso.

### Tope como atributo compuesto

- El tope se mide en días, por eso se guarda fecha de inicio y fecha de fin (entre ambas conforman el plazo) y el monto. Es un atributo compuesto.
- Hay que controlar que fecha de inicio <= fecha de fin.
- El tope no se renueva automáticamente. El usuario decide cuándo cargar un tope: puede ser que una semana no cargue y otra sí.

### Tipo de transacción

- Tipo puede ser Gasto (`G`) o Ingreso (`I`). Si es gasto, el monto se resta del dinero; si es ingreso, se suma. El monto es siempre positivo.

### Errores de la base como mensajes para el usuario

Algunas reglas viven en Postgres, y el servicio traduce sus códigos de error a mensajes claros:

| Código | Cuándo | Mensaje |
| --- | --- | --- |
| `P0001` | Un trigger rechaza la fila (`RAISE EXCEPTION`) | El texto del trigger, por ejemplo que no pertenecés al grupo. |
| `23505` | Clave repetida | "Ya hay un usuario con ese DNI", "Esa persona ya está en el grupo". |
| `23503` | Clave foránea inexistente | "No hay ningún usuario con ese DNI". |

---

## Login y sesiones

- La contraseña se guarda con **bcrypt**, nunca en texto plano.
- Al entrar se genera un token aleatorio de 32 bytes (`crypto/rand`) que se guarda en la tabla `sesion` con su vencimiento (30 días) y viaja en una cookie `HttpOnly` (JavaScript no la puede leer), `SameSite=Lax` y `Secure` en producción.
- Un middleware (`RequiereSesion`) envuelve todas las rutas privadas: busca la sesión, y si no existe o venció, manda al login. Si existe, guarda el DNI en el `context` del pedido para que los handlers lo usen.
- Cada handler que recibe un id (movimiento o grupo) verifica que sea del usuario logueado, así que nadie puede ver ni editar datos ajenos cambiando la URL.
- Cerrar sesión borra la fila de `sesion`, no solo la cookie.
- Después de 5 contraseñas mal seguidas, ese DNI queda bloqueado 15 minutos (429), aunque después acierte. La cuenta vive en memoria (`internal/service/intentos.go`), protegida con un mutex porque llegan logins en paralelo.
- La contraseña tiene que tener entre 8 y 72 caracteres, tanto al registrarse como al cambiarla (bcrypt no acepta más de 72 bytes).

## Derivación de tablas

`*` = puede ser nulo.

| Tabla | Columnas |
| --- | --- |
| Usuario | DNI (PK), Nombre, Apellido, Clave_hash, Dinero, Telegram_chat\* (único), Piso\*, Fecha_inicio_tope\*, Fecha_fin_tope\*, Monto_tope\* |
| Grupo | ID (PK), Nombre, DNI_Admin\* (FK) |
| Transaccion | ID (PK), DNI_Usuario (FK), ID_Grupo\* (FK), Fecha, Tipo, Monto, Descripcion\* |
| Pertenece | DNI_Usuario (PK, FK), ID_Grupo (PK, FK) |
| Sesion | Token (PK), DNI (FK), Vence |
| Vinculo | Codigo (PK), DNI (FK), Vence |
| Invitacion | ID_Grupo (PK, FK), DNI_Invitado (PK, FK), DNI_Invita (FK) |

El esquema completo está en [`db/schema.sql`](db/schema.sql).

![Diagrama entidad-relación](docs/diagrama.jpeg)

## Restricciones

- Tipo solo puede ser `G` o `I`.
- Monto mayor a 0.
- Las tres columnas del tope: todas cargadas o todas vacías.
- `fecha_inicio_tope <= fecha_fin_tope`.
- Transacción con grupo solo si el usuario pertenece a ese grupo (trigger).

## Triggers

- **De dinero (`fn_actualizar_dinero`):** se dispara AFTER INSERT, UPDATE y DELETE sobre `transaccion`. Primero deshace la versión vieja de la fila (OLD) y después aplica la nueva (NEW). Por ejemplo, si un gasto de Juan pasa a ser de Ana, se le devuelve el monto a Juan y se le resta a Ana. La resta se hace con `dinero = dinero - monto` dentro de Postgres, que es lo que evita perder transacciones (ver [Concurrencia](#concurrencia)).
- **De pertenencia a grupo (`fn_revisar_grupo`):** BEFORE INSERT OR UPDATE. Si un usuario quiere hacer una transacción en un grupo, DEBE estar en ese grupo. Es BEFORE porque quiero que salte el error antes de que se haga la inserción.

## Vistas

**`vista_piso_usuario`**: el dinero de cada usuario comparado con su piso.

| Estado | Cuándo |
| --- | --- |
| Sin piso | El usuario no tiene piso. |
| Piso superado | El dinero es menor al piso. |
| Cerca del piso | El dinero es menor a 1,5 veces el piso. |
| OK | Ninguno de los anteriores. |

**`vista_tope_usuario`**: lo gastado dentro del plazo del tope, comparado con el monto.

| Estado | Cuándo |
| --- | --- |
| Sin tope | El usuario no tiene tope. |
| Tope vencido | Hoy es después de la fecha de fin. |
| Tope no iniciado | Hoy es antes de la fecha de inicio. |
| Tope superado | Lo gastado llegó al monto. |
| Cerca del tope | Lo gastado llegó al 80% del monto. |
| Sin gastos | No hay gastos en el plazo. |
| OK | Ninguno de los anteriores. |

---

## Rutas

Las públicas no piden sesión. Las demás pasan por `RequiereSesion`.

| Método | Ruta | Qué hace |
| --- | --- | --- |
| GET, POST | `/login`, `/registro` | Pantallas y formularios de entrada (públicas). |
| POST | `/salir` | Cierra la sesión (pública). |
| POST | `/telegram` | Webhook del bot (pública, la protege un secreto, ver [Bot de Telegram](#bot-de-telegram)). |
| GET | `/salud` | Responde "ok" sin tocar la base (pública, ver [Deploy](#deploy)). |
| GET | `/` | Inicio: dinero, piso, tope y últimos movimientos. |
| GET | `/historial` | Todos los movimientos por mes. `?tipo=G` o `?tipo=I` filtra. |
| GET, POST | `/cargar` | Formulario y alta de un movimiento. |
| GET, PUT, DELETE | `/movimientos/{id}` | Editar, guardar y borrar un movimiento propio. |
| GET, POST | `/grupos` | Lista de grupos y alta de uno nuevo. |
| GET | `/grupos/{id}` | Detalle del grupo con sus miembros y gastos. |
| POST | `/grupos/{id}/miembros` | Invita a alguien por DNI. |
| POST | `/grupos/{id}/miembros/{dni}/quitar` | El admin quita a un miembro. |
| POST | `/invitaciones/{id}/aceptar`, `/invitaciones/{id}/rechazar` | Responde una invitación al grupo `{id}`. |
| POST | `/grupos/{id}/salir` | Sale del grupo. |
| GET | `/ajustes` | Piso, tope, contraseña, Telegram y cerrar sesión. |
| POST | `/ajustes/clave` | Cambia la contraseña (pide la actual). |
| POST, DELETE | `/ajustes/telegram` | Genera un código de vinculación o desvincula Telegram. |
| GET, PUT, DELETE | `/ajustes/piso`, `/ajustes/tope` | Ver, guardar y quitar (con `/editar` para el formulario). |

Las rutas que usa HTMX devuelven pedazos de HTML, no páginas enteras. Por ejemplo, guardar el piso devuelve solo la tarjeta del piso, que reemplaza al formulario.

---

## Deploy

- **Render** (plan gratis) compila con `go build -o app ./cmd/app` y corre `./app`. Lee el puerto de la variable `PORT`. Cada `git push` a `main` despliega solo.
- **Neon** (plan gratis) tiene la base, con la zona horaria `America/Argentina/Buenos_Aires`. La conexión llega por la variable `DATABASE_URL` y nunca está en el repo.
- Render apaga el servidor tras 15 minutos sin visitas. Un cron externo pide `/salud` cada 10 minutos para mantenerlo despierto. Como esa ruta no toca la base, Neon igual se apaga solo cuando nadie usa la app y no gasta horas de cómputo.

## Bot de Telegram

- **Vinculación:** en Ajustes se genera un código de 6 letras, de un solo uso y que vence en 10 minutos (tabla `vinculo`). El botón abre el bot con un *deep link* (`t.me/<bot>?start=CODIGO`), y Telegram le manda `/start CODIGO` al tocar Iniciar. La app busca y borra el código en una sola sentencia (`DELETE ... RETURNING dni`), así dos mensajes con el mismo código no pueden vincular dos veces, y guarda el `chat_id` en `usuario.telegram_chat` (`UNIQUE`).
- **Webhook, no polling:** Telegram hace un `POST /telegram` por cada mensaje, así que el servidor no consulta nada cuando nadie escribe. La respuesta va en el mismo pedido (`{"method":"sendMessage", ...}`), sin otra llamada a la API.
- **Seguridad:** la ruta es pública, pero solo acepta pedidos con el encabezado `X-Telegram-Bot-Api-Secret-Token` correcto, comparado en tiempo constante (`crypto/subtle`). El token del bot y el secreto viven en variables de entorno.
- **Mismo servicio que la web:** `gasto 1.500 super` arma el mismo `NuevaTransaccion` que el formulario, así que pasa por las mismas validaciones y el mismo trigger. Los montos se leen en formato argentino (`1.500,50`).

## En el celular

- **PWA:** `manifest.json` con íconos (incluido uno *maskable*), y un service worker en la raíz que guarda en caché el CSS y una página para cuando no hay internet. En Android se instala desde Chrome. En iPhone, desde Safari con "Compartir → Agregar a inicio".
- **APK:** generado con PWABuilder como *Trusted Web Activity*. El archivo `/.well-known/assetlinks.json` le demuestra a Android que la app y la web son del mismo dueño, y por eso abre sin barra de dirección.

---

## Concurrencia

### El problema

Si dos gastos de Juan llegan al mismo tiempo (por ejemplo, uno desde el celular y otro desde la compu) y el dinero se calculara en Go, cada pedido haría tres pasos: leer el dinero, calcular el nuevo y escribirlo.

| Momento | Pedido A (gasto 1.000) | Pedido B (gasto 500) |
| --- | --- | --- |
| 1 | lee 89.000 | lee 89.000 |
| 2 | calcula 88.000 | calcula 88.500 |
| 3 | escribe 88.000 | |
| 4 | | escribe 88.500 |

Queda en 88.500 cuando tendría que ser 87.500: B pisó el gasto de A. Es una actualización perdida (*lost update*). No da ningún error y solo pasa cuando los pedidos caen justo juntos.

### La demo

[`internal/demo/concurrencia_test.go`](internal/demo/concurrencia_test.go) lanza 50 gastos de $100 al mismo tiempo (con goroutines) contra el dinero de un usuario, con tres versiones:

| Versión | Qué hace | Perdido |
| --- | --- | --- |
| Ingenua | `SELECT`, calcula en Go, `UPDATE dinero = <valor>` | ~$4.800 (cambia en cada corrida) |
| `FOR UPDATE` | Abre una transacción, bloquea la fila al leer, calcula en Go, `UPDATE`, `COMMIT` | $0 |
| Atómica | Un solo `UPDATE dinero = dinero - monto` | $0 |

Con la ingenua, de 50 gastos solo se registran 2 o 3.

Para correrla: `make demo`.

### Por qué la app usa la atómica

- En el `UPDATE dinero = dinero - monto`, Postgres bloquea la fila mientras lee, resta y escribe. Si llega otro pedido, espera, y cuando entra ya ve el valor actualizado.
- El bloqueo está en la base, así que vale para cualquier programa que escriba (la web, un bot o una consulta a mano). Un mutex en Go solo protegería a un programa.
- Al estar en el trigger, ningún camino de la app puede olvidarse de actualizar el dinero.
- `FOR UPDATE` también es correcto, pero mantiene el bloqueo durante cuatro viajes a la base en vez de uno. Conviene cuando hay que decidir algo en Go con el valor leído, por ejemplo si el piso pasara a bloquear gastos.

---

## Tests

Con la base local levantada y el seed cargado (`make db`, `make seed`):

```
make test    # tests de seguridad
make carga   # prueba de carga (con la app corriendo en otra terminal: make run)
```

**Seguridad** ([`internal/web/seguridad_test.go`](internal/web/seguridad_test.go)). Cada test arma la app entera con `web.Rutas` y le manda pedidos como lo haría alguien que intenta algo indebido:

| Test | Qué intenta | Qué tiene que pasar |
| --- | --- | --- |
| `TestSinSesionVaAlLogin` | Entrar a pantallas privadas sin sesión | Redirige a `/login` |
| `TestSesionInventadaVaAlLogin` | Usar una cookie inventada | Redirige a `/login` |
| `TestClaveIncorrectaNoDaSesion` | Entrar con contraseña equivocada | 401 y sin cookie |
| `TestCookieDeSesionProtegida` | Leer la cookie desde JavaScript | La cookie es `HttpOnly` y `SameSite=Lax` |
| `TestNoVerNiBorrarMovimientoAjeno` | Ver, editar y borrar un gasto de otro cambiando el id | 404 y el gasto queda igual |
| `TestNoQuitarMiembroSinSerAdmin` | Quitar a alguien de un grupo sin ser admin | Sigue en el grupo |
| `TestNoVerGrupoAjeno` | Ver un grupo ajeno e invitar gente | 404 y ninguna invitación |
| `TestNoAceptarInvitacionQueNoExiste` | Entrar a un grupo sin invitación | No entra |
| `TestTelegramSinSecreto` | Mandar mensajes falsos al webhook | 401 |
| `TestHTMLSeEscapa` | Guardar `<script>` en una descripción | Se muestra como texto, no se ejecuta |
| `TestLoginSeBloqueaTrasCincoFallas` | Probar contraseñas una tras otra | Después de 5 fallas, 429 por 15 minutos aunque acierte |
| `TestClaveCortaNoSeAcepta` | Registrarse o cambiar a una contraseña de 7 caracteres | No se acepta |

**Carga** ([`cmd/carga`](cmd/carga/main.go)). Crea usuarios de prueba, cada uno entra por `/login` y carga gastos con varios pedidos en paralelo (así el trigger de dinero recibe muchas actualizaciones de la misma fila a la vez). Al final verifica que el dinero de cada usuario coincida con la suma de sus movimientos, y borra los usuarios de prueba. Resultado en una compu de 4 núcleos con todo local:

| Usuarios × pedidos a la vez | Gastos | Pedidos por segundo | 95% respondió en menos de | Fallidos | Plata descuadrada |
| --- | --- | --- | --- | --- | --- |
| 50 × 4 | 5.000 | ~2.900 | 76 ms | 0 | 0 |
| 200 × 8 | 16.000 | ~2.500 | 690 ms | 0 | 0 |

## Datos de prueba

El archivo [`db/seed.sql`](db/seed.sql) carga, solo para desarrollo local:

- Dos usuarios ficticios con contraseña `1234`, uno con tope y piso, otro sin.
- Un grupo "Casa" con los dos como miembros.
- Transacciones de los dos con fechas relativas a hoy (`CURRENT_DATE - n`), así los avisos de tope se ven siempre.
- El dinero de cada usuario lo calcula el trigger a partir de las transacciones, así que siempre es coherente.

Para cargarlo y verificarlo:

```
make seed
make control
```

## Lo que podría seguir

- Recuperar la contraseña por el bot de Telegram.
- Row Level Security en Postgres, como segunda barrera además de los chequeos en Go.
