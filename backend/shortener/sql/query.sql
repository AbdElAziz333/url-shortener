-- name: ListLinksByUser :many
SELECT * FROM link
WHERE user_id = $1 AND is_active
ORDER BY created_at DESC, id
LIMIT $2 OFFSET $3;

-- name: GetLinkByCode :one
SELECT * FROM link
WHERE code = $1 AND user_id = $2 AND is_active;

-- name: CreateLink :one
INSERT INTO link (user_id, code, original_url, description, max_clicks, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateLink :one
UPDATE link SET description = $3, max_clicks = $4, expires_at = $5
WHERE code = $1 AND user_id = $2 AND is_active
RETURNING *;

-- name: DeactivateLink :execrows
UPDATE link SET is_active = false
WHERE code = $1 AND user_id = $2 AND is_active;