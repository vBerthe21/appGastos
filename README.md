# App de gastos

Una app para anotar gastos personales y del hogar. Cada uno ve su plata disponible y su tope, y los que conviven ven además los gastos de la casa.

Hecha con Go, PostgreSQL (en Docker) y sqlc.

## Cómo correrlo

Hace falta Docker, Go y sqlc. Desde la carpeta del proyecto:

```
make db      # levanta Postgres y espera a que esté listo
make seed    # carga los datos de prueba
make run     # arranca el servidor en localhost:8080
```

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

## Alcance

La versión mínima tiene cinco piezas. Todo lo demás se agrega solo si sobra tiempo.

### Entra

1. **Usuarios y hogar.** Un usuario simple (nombre, sin contraseña) y un hogar con sus miembros.
2. **Plata disponible.** Los ingresos (por ejemplo, lo que manda tu mamá) la suben y los gastos la bajan.
3. **Gastos.** Monto, fecha, descripción y si es personal o del hogar. Se carga una sola vez: aparece en la pestaña personal y, si es del hogar, también en la familiar. Lo paga siempre quien lo carga y no genera deudas entre miembros.
4. **Tope.** Cuánto querés gastar como máximo entre una fecha de inicio y una de fin que elige el usuario. Solo cuentan los gastos de ese plazo, no se renueva solo y uno nuevo reemplaza al anterior. Avisa cuando te acercás (por ejemplo, al 80%) y cuando lo pasás. No bloquea.
5. **Piso.** Un mínimo de plata disponible (por ejemplo, $100.000). Avisa cuando te acercás y cuando lo pasás. No bloquea. Tope y piso son opcionales y los define cada usuario.

### Lo que la base tiene que garantizar

- Que ninguna transacción se pierda al actualizar la plata disponible, aunque lleguen dos al mismo tiempo (ver [Concurrencia](#concurrencia)).
- Que la plata disponible siempre coincida con ingresos menos gastos.

### Queda afuera

Login con contraseña, deudas entre miembros, categorías, gráficos, varias monedas y app nativa de celular (se usa desde el navegador del celular).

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

---

## Derivación de tablas

`*` = puede ser nulo.

| Tabla | Columnas |
| --- | --- |
| Usuario | DNI (PK), Nombre, Apellido, Dinero, Piso\*, Fecha_inicio_tope\*, Fecha_fin_tope\*, Monto_tope\* |
| Grupo | ID (PK), Nombre |
| Transaccion | ID (PK), DNI_Usuario (FK), ID_Grupo\* (FK), Fecha, Tipo, Monto, Descripcion\* |
| Pertenece | DNI_Usuario (PK, FK), ID_Grupo (PK, FK) |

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

## Endpoints

| Método | Ruta | Qué hace |
| --- | --- | --- |
| GET | `/usuarios/{dni}/transacciones` | Transacciones de un usuario, con su grupo o "Personal". |
| GET | `/grupos/{id}/transacciones` | Transacciones de un grupo. |
| GET | `/usuarios/{dni}/estado` | Dinero del usuario con los avisos de piso y tope. |
| POST | `/transacciones` | Crea una transacción. Responde 201 con el id. |
| PUT | `/transacciones/{id}` | Reemplaza una transacción. Responde 204. |
| DELETE | `/transacciones/{id}` | Borra una transacción. Responde 204. |

Los datos mal cargados (tipo distinto de G o I, monto no positivo, fecha inválida) responden 400 con el motivo, y un id o DNI que no existe responde 404.

Ejemplo de crear un gasto de la casa:

```
curl -i -d "dni=22222&grupo=1&fecha=2026-12-23&tipo=G&monto=1500.50&descripcion=supermercado" localhost:8080/transacciones
```

Sin `grupo`, el gasto es personal.

---

## Concurrencia

### El problema

Si dos gastos de Juan llegan al mismo tiempo (por ejemplo, uno desde el celular y otro desde el bot) y el dinero se calculara en Go, cada pedido haría tres pasos: leer el dinero, calcular el nuevo y escribirlo.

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
- El bloqueo está en la base, así que vale para cualquier programa que escriba (la web, el bot o una consulta a mano). Un mutex en Go solo protegería a un programa.
- Al estar en el trigger, ningún camino de la app puede olvidarse de actualizar el dinero.
- `FOR UPDATE` también es correcto, pero mantiene el bloqueo durante cuatro viajes a la base en vez de uno. Conviene cuando hay que decidir algo en Go con el valor leído, por ejemplo si el piso pasara a bloquear gastos.

---

## Datos de prueba

El archivo [`db/seed.sql`](db/seed.sql) carga:

- Dos usuarios, uno con tope y piso, otro sin.
- Un grupo "Casa" con los dos como miembros.
- Transacciones de los dos: ingresos, gastos personales y gastos de la casa.
- El dinero de cada usuario lo calcula el trigger a partir de las transacciones, así que siempre es coherente.

Para cargarlo y verificarlo:

```
make seed
make control
```
