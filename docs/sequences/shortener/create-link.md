```mermaid
sequenceDiagram
    actor Client
    participant MW as ResolveActor Middleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: POST /shortener/api/links {originalUrl, code?, description?, maxClicks?, expiresAt?}
    MW->>MW: ResolveActor (Bearer token OR guest cookie)
    alt Authorization header present but invalid
        MW-->>Client: 401 Unauthorized
    else No auth header
        MW->>MW: Actor{GuestID: guestID from cookie} (may be Nil)
    else Valid Bearer token
        MW->>MW: Actor{UserID: userID}
    end
    MW->>GW: next()
    GW->>GW: ShouldBindJSON (originalUrl required+url, others optional)
    alt invalid body
        GW-->>Client: 400 {error}
    else valid body
        GW->>GW: EnsureGuest (assigns guest cookie to first-time visitor)
        GW->>GW: ownerIDs(actor) -> exactly one of user_id/guest_id
        GW->>SH: gRPC CreateLink(userId|guestId, code, originalUrl, description, maxClicks, expiresAt)
        SH->>SH: parseOwner(userId, guestId)
        alt not exactly one owner
            SH-->>GW: InvalidArgument "exactly one of user_id or guest_id is required"
            GW-->>Client: 400 {error}
        else invalid uuid
            SH-->>GW: InvalidArgument "invalid user/guest id"
            GW-->>Client: 400 {error}
        else valid request
            SH->>SVC: Create(ctx, owner, code, originalURL, expiresAt, description, maxClicks)
            SVC->>SVC: validateURL, validateMaxClicks, normalizeExpiry
            alt invalid URL
                SVC-->>SH: ErrInvalidURL
                SH-->>GW: InvalidArgument
                GW-->>Client: 400
            else invalid max_clicks
                SVC-->>SH: ErrInvalidMaxClicks
                SH-->>GW: InvalidArgument
                GW-->>Client: 400
            else expiry not in the future
                SVC-->>SH: ErrInvalidExpiry
                SH-->>GW: InvalidArgument "expires_at must be in the future"
                GW-->>Client: 400
            else invalid custom code
                SVC-->>SH: ErrInvalidCode
                SH-->>GW: InvalidArgument
                GW-->>Client: 400
            else validation ok
                alt custom code provided
                    SVC->>DB: CreateLink (one attempt)
                    alt unique violation
                        DB-->>SVC: PgError 23505
                        SVC-->>SH: ErrCodeTaken
                        SH-->>GW: AlreadyExists
                        GW-->>Client: 409
                    else other error
                        DB-->>SVC: err
                        SVC-->>SH: "create link: err"
                        SH-->>GW: Internal
                        GW-->>Client: 500
                    else success
                        DB-->>SVC: row
                        SVC-->>SH: *Link
                        SH-->>GW: CreateLinkResponse
                        GW-->>Client: 201 {data: link}
                    end
                else code empty (auto-generate)
                    loop up to 5 attempts
                        SVC->>SVC: generateRandomCode(8) using crypto/rand
                        SVC->>DB: CreateLink
                        alt inserted
                            DB-->>SVC: row
                            Note over SVC: success, leave loop
                        else unique violation (23505)
                            DB-->>SVC: PgError 23505
                            Note over SVC: code collision, retry
                        else other error
                            DB-->>SVC: err
                            Note over SVC: leave loop with error
                        end
                    end
                    alt inserted
                        SVC-->>SH: *Link
                        SH-->>GW: CreateLinkResponse
                        GW-->>Client: 201 {data: link}
                    else all 5 attempts collided
                        SVC-->>SH: ErrCodeGen
                        SH-->>GW: Internal
                        GW-->>Client: 500
                    else other error
                        SVC-->>SH: wrapped error
                        SH-->>GW: Internal
                        GW-->>Client: 500
                    end
                end
            end
        end
    end
```
