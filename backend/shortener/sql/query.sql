-- name: ListLinksByOwner :many
SELECT * FROM link
WHERE (user_id = $1 OR guest_id = $2) AND is_active
ORDER BY created_at DESC, id
LIMIT $3 OFFSET $4;

-- name: GetLinkByCode :one
SELECT * FROM link
WHERE code = $1 AND (user_id = $2 OR guest_id = $3) AND is_active;

-- name: CreateLink :one
INSERT INTO link (user_id, guest_id, code, original_url, description, max_clicks, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateLink :one
UPDATE link SET description = $4, max_clicks = $5, expires_at = $6
WHERE code = $1 AND (user_id = $2 OR guest_id = $3) AND is_active
RETURNING *;

-- name: DeactivateLink :execrows
UPDATE link SET is_active = false
WHERE code = $1 AND (user_id = $2 OR guest_id = $3) AND is_active;

-- name: MergeGuestLinks :execrows
UPDATE link
SET user_id = $1, guest_id = NULL
WHERE guest_id = $2;