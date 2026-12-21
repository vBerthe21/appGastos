-- DOS USUARIOS, UNO CON TOPE Y PISO, OTRO SIN.
INSERT INTO usuario (dni, nombre, apellido, dinero, piso, fecha_inicio_tope, fecha_fin_tope, monto_tope) VALUES 
    (22222, 'juan', 'perez', 0, 100000, '2026-12-21', '2026-12-25', 50000);
INSERT INTO usuario (dni, nombre, apellido, dinero, piso, fecha_inicio_tope, fecha_fin_tope, monto_tope) VALUES 
    (11111, 'ana', 'perez', 0, NULL, NULL, NULL, NULL);


-- UN GRUPO CASA CON LOS 2 COMO MIEMBROS.
INSERT INTO grupo (nombre) VALUES ('casa');
INSERT INTO pertenece (dni_usuario, id_grupo) VALUES (22222, 1);
INSERT INTO pertenece (dni_usuario, id_grupo) VALUES (11111, 1);


-- 7 TRANSACCIONES: INGRESOS, GASTOS PERSONALES Y DE LA CASA, DE LOS 2.

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (22222, NULL, '2026-12-21', 'I', 100000, 'transferencia mama');
UPDATE usuario SET dinero = dinero + 100000 WHERE dni = 22222;

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, NULL, '2026-12-21', 'I', 1000000, 'sueldo');
UPDATE usuario SET dinero = dinero + 1000000 WHERE dni = 11111;

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (22222, 1, '2026-12-22', 'G', 10000, 'supermercado');
UPDATE usuario SET dinero = dinero - 10000 WHERE dni = 22222;

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, 1, '2026-12-22', 'G', 40000, 'supermercado');
UPDATE usuario SET dinero = dinero - 40000 WHERE dni = 11111;

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (22222, NULL, '2026-12-23', 'G', 1000, 'compra alfajor');
UPDATE usuario SET dinero = dinero - 1000 WHERE dni = 22222;

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, NULL, '2026-12-25', 'I', 2000000, 'sueldo');
UPDATE usuario SET dinero = dinero + 2000000 WHERE dni = 11111;

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, 1, '2026-12-27', 'G', 100000, 'pago alquiler');
UPDATE usuario SET dinero = dinero - 100000 WHERE dni = 11111;
