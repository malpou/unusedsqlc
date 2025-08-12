-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;

-- name: ListProducts :many
SELECT * FROM products;

-- name: DeleteProduct :exec
DELETE FROM products WHERE id = $1;