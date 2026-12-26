-- name: CrearGrupo :one
WITH nuevo AS (
    INSERT INTO grupo (nombre) VALUES (sqlc.arg(nombre)) RETURNING id
)
INSERT INTO pertenece (dni_usuario, id_grupo)
SELECT sqlc.arg(dni)::int, id FROM nuevo
RETURNING id_grupo;

-- name: AgregarMiembro :exec
INSERT INTO pertenece (dni_usuario, id_grupo) VALUES ($1, $2);