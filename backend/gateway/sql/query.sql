-- name: FindByEmail :one
SELECT id, email, password_hash, is_active, created_at, updated_at FROM users WHERE email = $1 LIMIT 1;

-- name: FindByID :one
SELECT id, email, is_active, created_at, updated_at FROM users WHERE id = $1 LIMIT 1;

-- name: CreateUser :exec
INSERT INTO users (email, password_hash, is_active) VALUES ($1, $2, $3);