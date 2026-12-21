# App de gastos

Una app para anotar gastos personales y del hogar. Cada uno ve su plata disponible y su tope, y los que conviven ven además los gastos de la casa.

## Alcance

La versión mínima tiene cinco piezas. Todo lo demás se agrega solo si sobra tiempo.

### Entra

1. **Usuarios y hogar.** Un usuario simple (nombre, sin contraseña) y un hogar con sus miembros.
2. **Plata disponible.** Los ingresos (por ejemplo, lo que manda tu mamá) la suben y los gastos la bajan.
3. **Gastos.** Monto, fecha, descripción y si es personal o del hogar. Se carga una sola vez: aparece en la pestaña personal y, si es del hogar, también en la familiar. Lo paga siempre quien lo carga y no genera deudas entre miembros.
4. **Tope.** Cuánto querés gastar como máximo entre una fecha de inicio y una de fin que elige el usuario. Solo cuentan los gastos de ese plazo, no se renueva solo y uno nuevo reemplaza al anterior. Avisa cuando te acercás (por ejemplo, al 80%) y cuando lo pasás. No bloquea.
5. **Piso.** Un mínimo de plata disponible (por ejemplo, $100.000). Avisa cuando te acercás y cuando lo pasás. No bloquea. Tope y piso son opcionales y los define cada usuario.

### Lo que la base tiene que garantizar

- Que ninguna transacción se pierda al actualizar la plata disponible, aunque lleguen dos al mismo tiempo.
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
- **Decisión:** se guarda como atributo en Usuario. Con muchas transacciones, sumarlas todas cada vez que se necesita el dinero es caro. El costo es que cada transacción nueva tiene que actualizar el dinero en la misma operación, y si llegan dos a la vez aparece la race condition.

### Transacciones en grupos

- Para poder anotar un gasto en un grupo, la persona tiene que estar en ese grupo. Es algo a chequear sobre el tema de roles y cómo se hacen al momento de crear los grupos.
Resuelto, es controlado por un trigger.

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
- Transacción con grupo solo si el usuario pertenece a ese grupo.


## Triggers
- De dinero: Se dispara con operaciones AFTER INSERT, DELETE y UPDATE. Un ejemplo es si un gasto de Juan cambia y ahora es de Ana, lo que
se hace es sumarle el dinero a Juan y se le resta a Ana.
- De pertenencia a grupo: BEFORE INSERT OR UPDATE. La idea es que si un usuario quiere hacer una transacción en un grupo, DEBE estar en
ese grupo. Es before porque quiero que salte el error antes de que se haga la inserción.

---

## Datos de prueba

El archivo [`db/seed.sql`](db/seed.sql) carga:

- Dos usuarios, uno con tope y piso, otro sin.
- Un grupo "Casa" con los dos como miembros.
- Transacciones de los dos: ingresos, gastos personales y gastos de la casa.
- El dinero de cada usuario se controla mediante triggers, asique siempre es coherente.

Para cargarlo, desde la carpeta del proyecto:

```
docker compose exec -T db psql -U appgastos -d appgastos < db/seed.sql
```
