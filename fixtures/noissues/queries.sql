-- name: GetAllUsers :many
SELECT * FROM users;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;