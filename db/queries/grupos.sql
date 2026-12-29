-- name: CrearGrupo :one
WITH nuevo AS (
    INSERT INTO grupo (nombre, dni_admin) VALUES (sqlc.arg(nombre), sqlc.arg(dni)::int) RETURNING id
)
INSERT INTO pertenece (dni_usuario, id_grupo)
SELECT sqlc.arg(dni)::int, id FROM nuevo
RETURNING id_grupo;

-- name: SalirDeGrupo :exec
DELETE FROM pertenece WHERE dni_usuario = $1 AND id_grupo = $2;

-- name: BorrarGrupoVacio :exec
DELETE FROM grupo g
WHERE g.id = $1
AND NOT EXISTS (SELECT 1 FROM pertenece p WHERE p.id_grupo = g.id);

-- name: Invitar :execrows
INSERT INTO invitacion (id_grupo, dni_invitado, dni_invita)
SELECT sqlc.arg(grupo)::int, sqlc.arg(invitado)::int, sqlc.arg(invita)::int
WHERE NOT EXISTS (
    SELECT 1 FROM pertenece
    WHERE id_grupo = sqlc.arg(grupo)::int AND dni_usuario = sqlc.arg(invitado)::int
);

-- name: InvitacionesPendientes :many
SELECT i.id_grupo, g.nombre AS grupo, u.nombre, u.apellido
FROM invitacion i
JOIN grupo g ON g.id = i.id_grupo
JOIN usuario u ON u.dni = i.dni_invita
WHERE i.dni_invitado = $1
ORDER BY g.nombre;

-- name: AceptarInvitacion :one
WITH borrada AS (
    DELETE FROM invitacion
    WHERE id_grupo = sqlc.arg(grupo)::int AND dni_invitado = sqlc.arg(dni)::int
    RETURNING id_grupo, dni_invitado
)
INSERT INTO pertenece (dni_usuario, id_grupo)
SELECT dni_invitado, id_grupo FROM borrada
RETURNING id_grupo;

-- name: RechazarInvitacion :exec
DELETE FROM invitacion WHERE id_grupo = $1 AND dni_invitado = $2;

-- name: AdminDeGrupo :one
SELECT COALESCE(dni_admin, 0)::int AS dni_admin FROM grupo WHERE id = $1;

-- name: QuitarMiembro :execrows
DELETE FROM pertenece p
USING grupo g
WHERE p.id_grupo = g.id
AND g.id = sqlc.arg(grupo)::int
AND g.dni_admin = sqlc.arg(admin)::int
AND p.dni_usuario = sqlc.arg(miembro)::int
AND p.dni_usuario <> g.dni_admin;

-- name: PasarAdmin :exec
UPDATE grupo
SET dni_admin = (
    SELECT dni_usuario FROM pertenece
    WHERE id_grupo = sqlc.arg(grupo)::int
    ORDER BY dni_usuario
    LIMIT 1
)
WHERE id = sqlc.arg(grupo)::int AND dni_admin = sqlc.arg(saliente)::int;