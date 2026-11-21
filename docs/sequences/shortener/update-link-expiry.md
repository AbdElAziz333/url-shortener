```mermaid
sequenceDiagram
    actor Client
    participant MW as ResolveActor Middleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: PATCH /shortener/api/links/:code {description?, maxClicks?, expiresAt?}
    MW->>MW: ResolveActor (Bearer token OR guest cookie)
    alt Authorization header present but invalid
        MW-->>Client: 401 Unauthorized
    else No auth header
        MW->>MW: Actor{GuestID: guestID from cookie} (may be Nil)
    else Valid Bearer token
        MW->>MW: Actor{UserID: userID}
    end
    MW->>GW: next()
    GW->>GW: requireActor -> GetActor
    alt Actor not set
        GW-->>Client: 401 Unauthorized
    else Actor has no owner (first-time visitor)
        GW-->>Client: 404 {error: link not found}
    else Valid actor
        GW->>GW: ShouldBindJSON (all fields optional)
        alt invalid body
            GW-->>Client: 400 {error}
        else valid body
            GW->>GW: ownerIDs(actor)
            GW->>SH: gRPC UpdateLink(userId|guestId, code, description, maxClicks, expiresAt)
            SH->>SH: parseOwner(userId, guestId)
            alt not exactly one owner or invalid uuid
                SH-->>GW: InvalidArgument
                GW-->>Client: 400 {error}
            else valid owner
                SH->>SVC: UpdateLink(ctx, owner, code, description, maxClicks, expiresAt)
                SVC->>SVC: validateMaxClicks, normalizeExpiry
                alt invalid max_clicks
                    SVC-->>SH: ErrInvalidMaxClicks
                    SH-->>GW: InvalidArgument
                    GW-->>Client: 400
                else expiry not in the future
                    SVC-->>SH: ErrInvalidExpiry
                    SH-->>GW: InvalidArgument "expires_at must be in the future"
                    GW-->>Client: 400
                else validation ok
                    SVC->>DB: UpdateLink(code, userID, guestID, description, maxClicks, expiresAt)
                    alt pgx.ErrNoRows
                        DB-->>SVC: ErrNoRows
                        SVC-->>SH: ErrNotFound
                        SH-->>GW: NotFound "link not found"
                        GW-->>Client: 404 {error: link not found}
                    else other DB error
                        DB-->>SVC: err
                        SVC-->>SH: "update link: err"
                        SH-->>GW: Internal "internal server error"
                        GW-->>Client: 500 {error: Internal Server Error}
                    else updated
                        DB-->>SVC: row
                        SVC-->>SH: *Link
                        SH->>SH: toProto
                        SH-->>GW: UpdateLinkResponse
                        GW->>GW: toLinkResponse
                        GW-->>Client: 200 {data: link}
                    end
                end
            end
        end
    end
```
