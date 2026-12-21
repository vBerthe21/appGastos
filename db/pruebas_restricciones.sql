-- CONSULTAS DONDE SE ROMPEN COSAS.

-- Error en el tipo de transacción, sólo puede ser I o G.
INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES
    (22222, 1, '2026-12-22', 'X', 10000, 'supermercado');

-- Error en el monto de la transacción, no puede ser negativo.
INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES
    (11111, 1, '2026-12-22', 'G', -40000, 'supermercado');

-- Error en fecha_inicio_tope, o todos los de tope son null, o ninguno lo es.
UPDATE usuario SET fecha_inicio_tope= '2026-12-22' where dni= 11111;

-- Error en fecha_fin_tope, es menor que fecha_inicio_tope.
UPDATE usuario SET fecha_fin_tope= '2026-12-20' where dni= 22222;

-- Error en id_grupo, no existe el grupo con id 5.
INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES
    (22222, 5, '2026-12-22', 'G', 10000, 'supermercado');

-- Error en roles de grupo, el usuario 22222 no es miembro del grupo amigos.
-- De momento pasa sin error porque no está el trigger de control, pero mas adelante si va a dar error.
BEGIN;
    INSERT INTO grupo(nombre) VALUES ('amigos');
    SELECT * FROM grupo;
    INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES
        (22222, (SELECT id FROM grupo WHERE nombre= 'amigos'), '2026-12-22', 'G', 10000, 'supermercado');
    SELECT * FROM transaccion;
ROLLBACK;

SELECT * FROM grupo;
