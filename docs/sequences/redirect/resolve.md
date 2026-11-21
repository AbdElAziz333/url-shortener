```mermaid
sequenceDiagram
    actor Client as Client (browser)
    participant H as Redirect Handler (Gin)
    participant S as Redirect Service
    participant DB as Querier (Postgres)

    Client->>H: GET /:code
    H->>H: log "Received resolve request"
    alt code is empty
        H-->>Client: 400 {error: code is required}
    else code present
        H->>S: ResolveCode(ctx, code)
        S->>DB: IncrementClickAndResolve(code)
        Note over DB: Atomic UPDATE: click_count+1,<br/>deactivate if max_clicks reached,<br/>WHERE is_active AND (expires_at IS NULL OR expires_at > now)<br/>AND (max_clicks IS NULL OR click_count < max_clicks)
        alt Success (row updated)
            DB-->>S: original_url
            S-->>H: Dto{Code, OriginalURL}
            H->>H: log "Successfully resolved code, redirecting"
            H-->>Client: 302 Found<br/>Location: originalURL
        else No rows updated (pgx.ErrNoRows)
            DB-->>S: pgx.ErrNoRows
            Note over S: Could be not found OR inactive/expired/out of clicks
            S->>DB: FindByCode(code)
            alt Link not found (pgx.ErrNoRows)
                DB-->>S: pgx.ErrNoRows
                S-->>H: ErrNotFound
                H->>H: log warn "Link not found"
                H-->>Client: 404 {error: link not found}
            else Link exists but inactive/expired/out of clicks
                DB-->>S: link row
                S-->>H: ErrLinkInactive
                H->>H: log warn "Link is inactive, expired or out of clicks"
                H-->>Client: 410 {error: link is not active or expired}
            else Other DB error
                DB-->>S: err
                S-->>H: "find by code: err"
                H->>H: log error "Failed to resolve code"
                H-->>Client: 500 {error: internal server error}
            end
        else Other DB error
            DB-->>S: err
            S-->>H: "resolve code: err"
            H->>H: log error "Failed to resolve code"
            H-->>Client: 500 {error: internal server error}
        end
    end
```
