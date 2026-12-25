-- name: ListarTransaccionesPorGrupo :many
SELECT u.nombre, u.apellido, t.id, t.fecha, t.monto, t.tipo, t.descripcion
FROM transaccion t
JOIN usuario u ON t.dni_usuario = u.dni
WHERE t.id_grupo = $1
ORDER BY t.fecha DESC, t.id DESC;

-- name: ListarTransaccionesPorUsuario :many
SELECT u.nombre, u.apellido, t.id, t.fecha, t.monto, t.tipo, t.descripcion, COALESCE(g.nombre, 'Personal') AS grupo 
FROM transaccion t
JOIN usuario u ON t.dni_usuario = u.dni
LEFT JOIN grupo g ON t.id_grupo = g.id
WHERE t.dni_usuario = $1
ORDER BY t.fecha DESC, t.id DESC;

-- name: CrearTransaccion :one
INSERT INTO transaccion (dni_usuario, id_grupo, fecha, tipo, monto, descripcion) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;

-- name: BorrarTransaccion :execrows
DELETE FROM transaccion WHERE id = $1;

-- name: EditarTransaccion :execrows
UPDATE transaccion SET dni_usuario = $2, id_grupo = $3, fecha = $4, tipo = $5, monto = $6, descripcion = $7 
WHERE id = $1;

-- name: ObtenerTransaccion :one
SELECT id, dni_usuario, id_grupo, fecha, tipo, monto, descripcion
FROM transaccion
WHERE id = $1;