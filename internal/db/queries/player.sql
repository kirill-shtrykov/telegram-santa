-- name: CreatePlayer :exec
INSERT INTO player (
    event, name, tg , present
) VALUES (
    ?, ?, ?, ?
);

-- name: Player :one
SELECT *
FROM player
WHERE id = ?;

-- name: PlayersByEvent :many
SELECT *
FROM player
WHERE event = ?;

-- name: DeletePlayer :exec
DELETE FROM player
WHERE id = ?;

-- name: DeletePlayersByEvent :exec
DELETE FROM player
WHERE event = ?;
