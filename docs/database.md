```mermaid
erDiagram
    users ||--o{ link : "owns (user_id)"

    users {
        uuid id PK
        citext email UK
        varchar password_hash
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    link {
        uuid id PK
        uuid user_id FK "nullable, exactly one of user_id/guest_id"
        uuid guest_id FK "nullable, exactly one of user_id/guest_id"
        varchar code UK
        text original_url
        text description
        int max_clicks "nullable, > 0"
        timestamptz expires_at
        int click_count "default 0"
        timestamptz last_accessed_at
        boolean is_active "default true"
        timestamptz created_at
        timestamptz updated_at
    }
```
