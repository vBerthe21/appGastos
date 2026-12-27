-- name: CrearGrupo :one
WITH nuevo AS (
    INSERT INTO grupo (nombre) VALUES (sqlc.arg(nombre)) RETURNING id
)
INSERT INTO pertenece (dni_usuario, id_grupo)
SELECT sqlc.arg(dni)::int, id FROM nuevo
RETURNING id_grupo;

-- name: AgregarMiembro :exec
INSERT INTO pertenece (dni_usuario, id_grupo) VALUES ($1, $2);

-- name: SalirDeGrupo :exec
DELETE FROM pertenece WHERE dni_usuario = $1 AND id_grupo = $2;

-- name: BorrarGrupoVacio :exec
DELETE FROM grupo g
WHERE g.id = $1
  AND NOT EXISTS (SELECT 1 FROM pertenece p WHERE p.id_grupo = g.id);