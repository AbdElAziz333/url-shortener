```mermaid
sequenceDiagram
    actor Client as Client (browser)
    participant H as Redirect Handler (Gin)
    participant S as Redirect Service
    participant R as Redis (cache)
    participant DB as Querier (Postgres)

    Client->>H: GET /:code
    H->>H: log "Received resolve request"
    alt code is empty
        H-->>Client: 400 {error: code is required}
    else code present
        H->>S: ResolveCode(ctx, code)
        S->>R: GET code
        alt cache hit (err is nil and url is not empty)
            R-->>S: originalURL
            S-->>H: Dto{Code, OriginalURL}
            H-->>Client: 302 Found<br/>Location: originalURL
        else cache miss or Redis error
            alt miss (redis.Nil or empty value)
                R-->>S: redis.Nil
                Note over S: log "Cache miss"
            else Redis error
                R-->>S: err
                Note over S: log warn "Cache lookup error",<br/>fall through to the database
            end
            S->>DB: FindByCode(code)
            alt pgx.ErrNoRows
                DB-->>S: ErrNoRows
                S-->>H: ErrNotFound
                H->>H: log error "Failed to resolve code"
                H-->>Client: 404 {error: link not found}
            else other DB error
                DB-->>S: err
                S-->>H: "find by code: err"
                H->>H: log error "Failed to resolve code"
                H-->>Client: 404 {error: find by code: err}
            else row found
                DB-->>S: link
                S->>S: expiryInstant(link.ExpiresAt)<br/>= midnight UTC of the day AFTER expires_at<br/>ttl = time.Until(expiryInstant)
                alt link inactive or ttl <= 0
                    S-->>H: ErrLinkInactive
                    H->>H: log warn "Link is inactive or expired"
                    H-->>Client: 410 {error: link is not active or expired}
                else link active and not expired
                    S->>R: SET code originalURL (TTL = remaining lifetime)
                    alt write ok
                        R-->>S: OK
                        Note over S: log "Successfully wrote to cache"
                    else write failed
                        R-->>S: err
                        Note over S: log warn, best effort,<br/>redirect is not affected
                    end
                    S-->>H: Dto{Code, OriginalURL}
                    H->>H: log "Successfully resolved code"
                    H-->>Client: 302 Found<br/>Location: originalURL
                end
            end
        end
    end
```