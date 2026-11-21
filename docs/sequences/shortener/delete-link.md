```mermaid
sequenceDiagram
    actor Client
    participant MW as ResolveActor Middleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: DELETE /shortener/api/links/:code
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
        GW->>GW: ownerIDs(actor)
        GW->>SH: gRPC DeleteLink(userId|guestId, code)
        SH->>SH: parseOwner(userId, guestId)
        alt not exactly one owner or invalid uuid
            SH-->>GW: InvalidArgument
            GW-->>Client: 400 {error}
        else valid owner
            SH->>SVC: Delete(ctx, owner, code)
            SVC->>DB: DeactivateLink(code, userID, guestID) (soft delete)
            alt DB error
                DB-->>SVC: err
                SVC-->>SH: "delete link: err"
                SH-->>GW: Internal "internal server error"
                GW-->>Client: 500 {error: Internal Server Error}
            else 0 rows affected
                DB-->>SVC: n = 0
                SVC-->>SH: ErrNotFound
                SH-->>GW: NotFound "link not found"
                GW-->>Client: 404 {error: link not found}
            else 1 row affected
                DB-->>SVC: n = 1
                SVC-->>SH: nil
                SH-->>GW: emptypb.Empty
                GW-->>Client: 204 No Content
            end
        end
    end
```
