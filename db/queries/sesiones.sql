-- name: ObtenerClave :one
SELECT clave_hash FROM usuario WHERE dni = $1;

-- name: CrearSesion :exec
INSERT INTO sesion (token, dni, vence) VALUES ($1, $2, $3);

-- name: UsuarioDeSesion :one
SELECT dni FROM sesion WHERE token = $1 AND vence > now();

-- name: BorrarSesion :exec
DELETE FROM sesion WHERE token = $1;