-- name: AddEvent :exec
INSERT INTO event (
    id, token, price
) VALUES (
    ?, ?, ?
);

-- name: Event :many
SELECT *
FROM event;

-- name: DeleteEvent :exec
DELETE FROM event
WHERE id = ?;
