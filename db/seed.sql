-- DOS USUARIOS, UNO CON TOPE Y PISO, OTRO SIN.
INSERT INTO usuario (dni, nombre, apellido, dinero, piso, fecha_inicio_tope, fecha_fin_tope, monto_tope, clave_hash) VALUES 
    (22222, 'Juan', 'Perez', 0, 100000, CURRENT_DATE - 3, CURRENT_DATE + 4, 50000, '$2a$10$y/xGRqf2cTFjfEwEjNGw..nKhNovFIQmuJps0VKsZK8m1UTzgdp4u');
INSERT INTO usuario (dni, nombre, apellido, dinero, piso, fecha_inicio_tope, fecha_fin_tope, monto_tope, clave_hash) VALUES 
    (11111, 'Ana', 'Perez', 0, NULL, NULL, NULL, NULL, '$2a$10$y/xGRqf2cTFjfEwEjNGw..nKhNovFIQmuJps0VKsZK8m1UTzgdp4u');


-- UN GRUPO CASA CON LOS 2 COMO MIEMBROS.
INSERT INTO grupo (nombre, dni_admin) VALUES ('Casa', 22222);
INSERT INTO pertenece (dni_usuario, id_grupo) VALUES (22222, 1);
INSERT INTO pertenece (dni_usuario, id_grupo) VALUES (11111, 1);


-- 7 TRANSACCIONES: INGRESOS, GASTOS PERSONALES Y DE LA CASA, DE LOS 2.

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (22222, NULL, CURRENT_DATE - 5, 'I', 100000, 'Transferencia mama');

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, NULL, CURRENT_DATE - 5, 'I', 1000000, 'Sueldo');

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (22222, 1, CURRENT_DATE - 4, 'G', 10000, 'Supermercado');

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, 1, CURRENT_DATE - 4, 'G', 40000, 'Supermercado');

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (22222, NULL, CURRENT_DATE - 3, 'G', 1000, 'Compra alfajor');

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, NULL, CURRENT_DATE - 1, 'I', 2000000, 'Sueldo');

INSERT INTO transaccion(dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES 
    (11111, 1, CURRENT_DATE - 2, 'G', 100000, 'Pago alquiler');
