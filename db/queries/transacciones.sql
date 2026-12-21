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