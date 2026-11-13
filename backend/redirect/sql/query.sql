-- name: FindByCode :one
SELECT code, original_url, expires_at, max_clicks, click_count, is_active
FROM link
WHERE code = $1 AND is_active = true
LIMIT 1;

-- name: IncrementClickAndResolve :one
UPDATE link
SET
    click_count = click_count + 1,
    last_accessed_at = CURRENT_TIMESTAMP,
    is_active = CASE
        WHEN max_clicks IS NOT NULL AND click_count + 1 >= max_clicks THEN FALSE
        ELSE is_active
    END
WHERE code = $1
    AND is_active = TRUE
    AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP)
    AND (max_clicks IS NULL OR click_count < max_clicks)
RETURNING original_url;