```mermaid
erDiagram
    users ||--o{ link : has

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
        uuid user_id FK
        text code UK
        text original_url
        timestamptz expires_at
        boolean is_active
        timestamptz created_at
    }
```