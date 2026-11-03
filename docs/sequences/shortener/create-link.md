```mermaid
sequenceDiagram
    actor Client
    participant MW as AccessTokenMiddleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: POST /shortener/api/links {original_url, expires_at?}
    alt token missing or invalid
        MW-->>Client: 401
    else token valid
        MW->>MW: c.Set(UserIDKey, userID)
        MW->>GW: next()
        GW->>GW: ShouldBindJSON<br/>original_url required + url, expires_at optional
        alt invalid body
            GW-->>Client: 400 {error}
        else valid body
            GW->>GW: build request (set ExpiresAt only if provided)
            GW->>SH: gRPC CreateLink(userId, originalUrl, expiresAt?)
            SH->>SH: parseUserID(userId)
            alt invalid uuid
                SH-->>GW: InvalidArgument "invalid user id"
                GW-->>Client: 400 {error: invalid user id}
            else expires_at missing
                SH-->>GW: InvalidArgument "expires_at is required"
                GW-->>Client: 400 {error: expires_at is required}
            else valid request
                SH->>SVC: Create(ctx, userID, originalURL, expiresAt)
                SVC->>SVC: normalizeExpiry (truncate to UTC midnight)
                alt expiry not strictly after today (UTC)
                    SVC-->>SH: ErrInvalidExpiry
                    SH-->>GW: InvalidArgument "expires_at must be in the future"
                    GW-->>Client: 400 {error: expires_at must be in the future}
                else expiry ok
                    loop until inserted, up to 5 attempts
                        SVC->>SVC: generateRandomCode(8) using crypto/rand
                        SVC->>DB: CreateLink(userID, code, originalUrl, expiry)
                        alt inserted
                            DB-->>SVC: row
                            Note over SVC: success, leave loop
                        else unique violation (23505)
                            DB-->>SVC: PgError 23505
                            Note over SVC: code collision, try a new code
                        else other error (DB or code generation)
                            DB-->>SVC: err
                            Note over SVC: leave loop with wrapped error
                        end
                    end
                    alt inserted
                        SVC-->>SH: *Link
                        SH->>SH: toProto
                        SH-->>GW: CreateLinkResponse
                        GW->>GW: linkToJSON
                        GW-->>Client: 201 {data: link}
                    else all 5 attempts collided
                        SVC-->>SH: ErrCodeGen
                        SH->>SH: toStatus (default branch): log error
                        SH-->>GW: Internal "internal server error"
                        GW-->>Client: 500 {error: Internal Server Error}
                    else other error
                        SVC-->>SH: "create link: err" or "generate code: err"
                        SH->>SH: toStatus (default branch): log error
                        SH-->>GW: Internal "internal server error"
                        GW-->>Client: 500 {error: Internal Server Error}
                    end
                end
            end
        end
    end
```