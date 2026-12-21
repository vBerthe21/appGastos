-- Consulta de control:
SELECT dni, nombre, apellido, dinero, COALESCE (SUM(CASE WHEN (tipo = 'I') THEN monto ELSE -monto END), 0) AS dinero_calculado
FROM usuario
LEFT JOIN transaccion ON usuario.dni = transaccion.dni_usuario
GROUP BY usuario.dni;