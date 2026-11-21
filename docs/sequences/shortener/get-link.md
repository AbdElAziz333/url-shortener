```mermaid
sequenceDiagram
    actor Client
    participant MW as ResolveActor Middleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: GET /shortener/api/links/:code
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
    alt Actor not set (middleware didn't run)
        GW-->>Client: 401 Unauthorized
    else Actor has no owner (first-time visitor)
        GW-->>Client: 404 {error: link not found}
    else Valid actor
        GW->>GW: ownerIDs(actor) -> exactly one of user_id/guest_id
        GW->>SH: gRPC GetLink(userId|guestId, code)
        SH->>SH: parseOwner(userId, guestId)
        alt not exactly one owner or invalid uuid
            SH-->>GW: InvalidArgument
            GW-->>Client: 400 {error}
        else valid owner
            SH->>SVC: Get(ctx, owner, code)
            SVC->>DB: GetLinkByCode(code, userID, guestID)
            alt pgx.ErrNoRows
                DB-->>SVC: ErrNoRows
                SVC-->>SH: ErrNotFound
                SH-->>GW: NotFound "link not found"
                GW-->>Client: 404 {error: link not found}
            else other DB error
                DB-->>SVC: err
                SVC-->>SH: "get link: err"
                SH-->>GW: Internal "internal server error"
                GW-->>Client: 500 {error: Internal Server Error}
            else found
                DB-->>SVC: row
                SVC-->>SH: *Link
                SH->>SH: toProto
                SH-->>GW: GetLinkResponse
                GW->>GW: toLinkResponse
                GW-->>Client: 200 {data: link}
            end
        end
    end
```
