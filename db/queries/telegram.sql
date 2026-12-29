-- name: CrearVinculo :exec
INSERT INTO vinculo (codigo, dni, vence) VALUES ($1, $2, $3);

-- name: UsarVinculo :one
DELETE FROM vinculo WHERE codigo = $1 AND vence > now() RETURNING dni;

-- name: VincularTelegram :exec
UPDATE usuario SET telegram_chat = sqlc.arg(chat)::bigint WHERE dni = sqlc.arg(dni);

-- name: DesvincularTelegram :exec
UPDATE usuario SET telegram_chat = NULL WHERE dni = $1;

-- name: TelegramVinculado :one
SELECT (telegram_chat IS NOT NULL)::boolean AS vinculado FROM usuario WHERE dni = $1;

-- name: UsuarioDeChat :one
SELECT dni FROM usuario WHERE telegram_chat = sqlc.arg(chat)::bigint;