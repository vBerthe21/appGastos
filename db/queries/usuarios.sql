-- name: EstadoUsuario :one
SELECT p.dni, p.nombre, p.apellido, p.dinero, p.piso, p.estado_piso, t.monto_tope, t.gastado, t.estado_tope
FROM vista_piso_usuario p
JOIN vista_tope_usuario t ON p.dni = t.dni
WHERE p.dni = $1;