CREATE EXTENSION IF NOT EXISTS pgcrypto;
UPDATE usuario SET clave_hash = crypt('cambiame123', gen_salt('bf', 10)) WHERE dni = 33333;

CREATE TABLE usuario(
    dni int NOT NULL PRIMARY KEY,
    nombre VARCHAR(255) NOT NULL,
    apellido VARCHAR(255) NOT NULL,
    dinero numeric(12,2) NOT NULL DEFAULT 0,
    piso numeric(12,2),
    fecha_inicio_tope date,
    fecha_fin_tope date,
    monto_tope numeric(12,2),
    clave_hash TEXT NOT NULL,
    telegram_chat BIGINT UNIQUE,

    CONSTRAINT chk_fechas CHECK (fecha_inicio_tope <= fecha_fin_tope),

    CONSTRAINT chk_tope CHECK ((fecha_inicio_tope IS NULL AND fecha_fin_tope IS NULL AND monto_tope IS NULL) OR 
        (fecha_inicio_tope IS NOT NULL AND fecha_fin_tope IS NOT NULL AND monto_tope IS NOT NULL))
);

CREATE TABLE grupo(
    id SERIAL PRIMARY KEY,
    nombre VARCHAR(255) NOT NULL,
    dni_admin INT REFERENCES usuario(dni) ON DELETE SET NULL
);

CREATE TABLE transaccion(
    id SERIAL PRIMARY KEY,
    dni_usuario int NOT NULL,
    id_grupo int,
    fecha date NOT NULL,
    tipo VARCHAR(1) NOT NULL,
    monto numeric(12,2) NOT NULL,
    descripcion VARCHAR(255),

    CONSTRAINT fk_transaccion_usuario FOREIGN KEY (dni_usuario)
        REFERENCES usuario(dni)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    CONSTRAINT fk_transaccion_grupo FOREIGN KEY (id_grupo)
        REFERENCES grupo(id)
        ON DELETE SET NULL
        ON UPDATE CASCADE,

    CONSTRAINT chk_tipo CHECK (tipo IN ('G', 'I')),
    CONSTRAINT chk_monto CHECK (monto > 0)
);

CREATE TABLE pertenece(
    dni_usuario int NOT NULL,
    id_grupo int NOT NULL,

    CONSTRAINT pk_pertenece PRIMARY KEY(dni_usuario, id_grupo),
    CONSTRAINT fk_pertenece_usuario FOREIGN KEY (dni_usuario)
        REFERENCES usuario (dni)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    CONSTRAINT fk_pertenece_grupo FOREIGN KEY (id_grupo)
        REFERENCES grupo(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE

);

CREATE OR REPLACE FUNCTION fn_actualizar_dinero_transaccion()
RETURNS TRIGGER AS $$
BEGIN

    IF (TG_OP = 'DELETE' OR TG_OP = 'UPDATE') THEN
        IF (OLD.tipo = 'I') THEN
            UPDATE usuario SET dinero = dinero - OLD.monto WHERE dni = OLD.dni_usuario;
        ELSIF (OLD.tipo = 'G') THEN
            UPDATE usuario SET dinero = dinero + OLD.monto WHERE dni= OLD.dni_usuario;
        END IF;
    END IF;

    IF (TG_OP = 'INSERT' OR TG_OP = 'UPDATE') THEN
        IF (NEW.tipo = 'I') THEN
            UPDATE usuario SET dinero = dinero + NEW.monto WHERE dni = NEW.dni_usuario;
        ELSIF (NEW.tipo = 'G') THEN
            UPDATE usuario SET dinero = dinero - NEW.monto WHERE dni= NEW.dni_usuario;
        END IF;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER tr_actualizar_dinero_transaccion
AFTER INSERT OR UPDATE OR DELETE ON transaccion
FOR EACH ROW
EXECUTE FUNCTION fn_actualizar_dinero_transaccion();

CREATE OR REPLACE FUNCTION fn_revisar_grupo()
RETURNS TRIGGER AS $$
BEGIN
    IF (NEW.id_grupo IS NOT NULL) THEN
        IF NOT EXISTS(
            SELECT 1 FROM pertenece
            WHERE dni_usuario = NEW.dni_usuario AND id_grupo = NEW.id_grupo
        ) THEN
            RAISE EXCEPTION 'El usuario % no pertenece al grupo %', NEW.dni_usuario, NEW.id_grupo;
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER tr_revisar_grupo
BEFORE INSERT OR UPDATE ON transaccion
FOR EACH ROW
EXECUTE FUNCTION fn_revisar_grupo();

CREATE OR REPLACE VIEW vista_piso_usuario AS
SELECT dni, nombre, apellido, dinero, piso, CASE WHEN 
    piso IS NULL THEN 'Sin piso'
    WHEN dinero < piso THEN 'Piso superado'
    WHEN dinero < piso * 1.5 THEN 'Cerca del piso'
    ELSE 'OK'
    END
as estado_piso
FROM usuario;

CREATE OR REPLACE VIEW vista_tope_usuario AS
SELECT dni, nombre, apellido, dinero, monto_tope, fecha_inicio_tope, fecha_fin_tope, COALESCE(SUM(t.monto), 0)::numeric(12,2) AS gastado, CASE WHEN 
    monto_tope IS NULL THEN 'Sin tope'
    WHEN CURRENT_DATE > fecha_fin_tope THEN 'Tope vencido'
    WHEN CURRENT_DATE < fecha_inicio_tope THEN 'Tope no iniciado'
    WHEN SUM(t.monto) >= monto_tope THEN 'Tope superado'
    WHEN SUM(t.monto) >= monto_tope * 0.8 THEN 'Cerca del tope'
    WHEN COALESCE(SUM(t.monto), 0) = 0 THEN 'Sin gastos'
    ELSE 'OK'
    END
as estado_tope
FROM usuario
LEFT JOIN transaccion t ON usuario.dni = t.dni_usuario AND t.fecha BETWEEN fecha_inicio_tope AND fecha_fin_tope AND t.tipo = 'G'
GROUP BY usuario.dni;

CREATE TABLE sesion (
    token      TEXT PRIMARY KEY,
    dni        INT NOT NULL REFERENCES usuario(dni) ON DELETE CASCADE,
    vence      TIMESTAMPTZ NOT NULL
);

CREATE TABLE vinculo (
    codigo TEXT PRIMARY KEY,
    dni INT NOT NULL REFERENCES usuario(dni) ON DELETE CASCADE,
    vence TIMESTAMPTZ NOT NULL
);

CREATE TABLE invitacion (
    id_grupo INT NOT NULL REFERENCES grupo(id) ON DELETE CASCADE,
    dni_invitado INT NOT NULL REFERENCES usuario(dni) ON DELETE CASCADE,
    dni_invita INT NOT NULL REFERENCES usuario(dni) ON DELETE CASCADE,
    PRIMARY KEY (id_grupo, dni_invitado)
);