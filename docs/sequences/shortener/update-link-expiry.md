```mermaid
sequenceDiagram
    actor Client
    participant MW as AccessTokenMiddleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: PATCH /shortener/api/links/:code/expiry {expires_at}
    alt token missing or invalid
        MW-->>Client: 401
    else token valid
        MW->>MW: c.Set(UserIDKey, userID)
        MW->>GW: next()
        GW->>GW: ShouldBindJSON (expires_at required)
        alt invalid body
            GW-->>Client: 400 {error}
        else valid body
            GW->>SH: gRPC UpdateLinkExpiry(userId, code, expiresAt)
            SH->>SH: parseUserID(userId)
            alt invalid uuid
                SH-->>GW: InvalidArgument "invalid user id"
                GW-->>Client: 400 {error: invalid user id}
            else expires_at nil
                SH-->>GW: InvalidArgument "expires_at is required"
                GW-->>Client: 400 {error: expires_at is required}
            else valid request
                SH->>SVC: UpdateExpiry(ctx, userID, code, expiresAt)
                SVC->>SVC: normalizeExpiry (truncate to UTC midnight)
                alt expiry not strictly after today (UTC)
                    SVC-->>SH: ErrInvalidExpiry
                    SH-->>GW: InvalidArgument "expires_at must be in the future"
                    GW-->>Client: 400 {error: expires_at must be in the future}
                else expiry ok
                    SVC->>DB: UpdateLinkExpiry(code, userID, expiry)
                    alt pgx.ErrNoRows
                        DB-->>SVC: ErrNoRows
                        SVC->>SVC: wrapErr maps to ErrNotFound
                        SVC-->>SH: ErrNotFound
                        SH-->>GW: NotFound "link not found"
                        GW-->>Client: 404 {error: link not found}
                    else other DB error
                        DB-->>SVC: err
                        SVC-->>SH: "update expiry: err"
                        SH->>SH: toStatus (default branch): log error
                        SH-->>GW: Internal "internal server error"
                        GW-->>Client: 500 {error: Internal Server Error}
                    else updated
                        DB-->>SVC: row
                        SVC-->>SH: *Link (discarded by the gRPC handler)
                        SH-->>GW: emptypb.Empty
                        GW-->>Client: 200 {message: successfully updated expiry}
                    end
                end
            end
        end
    end
```