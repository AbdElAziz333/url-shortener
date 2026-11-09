CREATE TABLE IF NOT EXISTS link (
    id UUID NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    code VARCHAR(50) NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9_-]{4,50}$'),
    original_url TEXT NOT NULL,
    expires_at TIMESTAMPTZ,
    description TEXT,
    last_accessed_at TIMESTAMPTZ,
    max_clicks INT CHECK (max_clicks IS NULL OR max_clicks > 0),
    click_count INT NOT NULL DEFAULT 0 CHECK (click_count >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_link_user_created ON link(user_id, created_at DESC, id) WHERE is_active;

CREATE OR REPLACE FUNCTION set_link_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS update_link_modtime ON link;

CREATE TRIGGER update_link_modtime
    BEFORE UPDATE ON link
    FOR EACH ROW
    WHEN (
        OLD.original_url IS DISTINCT FROM NEW.original_url
        OR OLD.description IS DISTINCT FROM NEW.description
        OR OLD.expires_at IS DISTINCT FROM NEW.expires_at
        OR OLD.max_clicks IS DISTINCT FROM NEW.max_clicks
        OR OLD.is_active IS DISTINCT FROM NEW.is_active
        OR OLD.code IS DISTINCT FROM NEW.code
    )
    EXECUTE FUNCTION set_link_updated_at();