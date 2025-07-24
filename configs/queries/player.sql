-- name: FindPlayerByID :one
SELECT * FROM player WHERE id = $1;

-- name: FindPlayerByName :one
SELECT * FROM player WHERE name = $1;

-- name: FindPlayerByLevel :many
SELECT * FROM player WHERE level = $1;

-- name: Create :one
INSERT INTO player (name, class, level, coin, created_at, updated_at)
VALUES ($1, $2, 1, 0, now(), now())
RETURNING *;

-- name: UpdateLevel :exec
UPDATE player SET level = $1 WHERE id = $2;