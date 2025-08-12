-- name: GetUser :one
SELECT id, name FROM users WHERE id = $1;

-- name: UnusedQuery :one
SELECT * FROM users WHERE active = true;