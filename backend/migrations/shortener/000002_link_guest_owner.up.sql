ALTER TABLE link ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE link ADD COLUMN guest_id UUID;

-- exactly one owner: a user or a guest
ALTER TABLE link ADD CONSTRAINT link_owner_check
    CHECK (num_nonnulls(user_id, guest_id) = 1);

CREATE INDEX IF NOT EXISTS idx_link_guest_created
    ON link (guest_id, created_at DESC, id)
    WHERE guest_id IS NOT NULL AND is_active;