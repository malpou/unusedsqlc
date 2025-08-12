-- name: GetUser :one
SELECT id, name FROM users WHERE id = $1;

-- name: ListUsers :many
SELECT id, name FROM users;

-- name: CreateUser :exec
INSERT INTO users (name) VALUES ($1);

-- name: UpdateUser :exec
UPDATE users SET name = $2 WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: UnusedQuery :one
SELECT * FROM users WHERE active = true;