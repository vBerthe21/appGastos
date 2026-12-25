-- name: EstadoUsuario :one
SELECT p.dni, p.nombre, p.apellido, p.dinero, p.piso, p.estado_piso,
      t.monto_tope, t.gastado, t.estado_tope,
      u.fecha_inicio_tope, u.fecha_fin_tope
FROM vista_piso_usuario p
JOIN vista_tope_usuario t ON p.dni = t.dni
JOIN usuario u ON u.dni = p.dni
WHERE p.dni = $1;

-- name: ListarGruposDeUsuario :many
SELECT g.id, g.nombre,
  COALESCE(SUM(t.monto), 0)::numeric(12,2) AS gastado_mes,
  COALESCE(SUM(CASE WHEN t.dni_usuario = $1 THEN t.monto ELSE 0 END), 0)::numeric(12,2) AS aporte_usuario
FROM pertenece p
JOIN grupo g ON g.id = p.id_grupo
LEFT JOIN transaccion t ON t.id_grupo = g.id
  AND t.tipo = 'G'
  AND date_trunc('month', t.fecha) = date_trunc('month', CURRENT_DATE)
WHERE p.dni_usuario = $1
GROUP BY g.id, g.nombre
ORDER BY g.nombre;

-- name: ListarAportesDeGrupo :many
SELECT u.dni, u.nombre, u.apellido,
  COALESCE(SUM(t.monto), 0)::numeric(12,2) AS gastado_mes
FROM pertenece p
JOIN usuario u ON u.dni = p.dni_usuario
LEFT JOIN transaccion t ON t.dni_usuario = u.dni
  AND t.id_grupo = p.id_grupo
  AND t.tipo = 'G'
  AND date_trunc('month', t.fecha) = date_trunc('month', CURRENT_DATE)
WHERE p.id_grupo = $1
GROUP BY u.dni, u.nombre, u.apellido
ORDER BY gastado_mes DESC;

-- name: CambiarPiso :execrows
UPDATE usuario SET piso = $2 WHERE dni = $1;

-- name: CambiarTope :execrows
UPDATE usuario
SET monto_tope = $2, fecha_inicio_tope = $3, fecha_fin_tope = $4
WHERE dni = $1;