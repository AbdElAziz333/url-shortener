```mermaid
sequenceDiagram
    actor Client
    participant MW as ResolveActor Middleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: GET /shortener/api/links?limit=&offset=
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
        GW-->>Client: 200 {data: []}
    else Valid actor
        GW->>GW: Atoi(limit, default 20) and Atoi(offset, default 0)
        GW->>GW: ownerIDs(actor)
        GW->>SH: gRPC ListLinks(userId|guestId, limit, offset)
        SH->>SH: parseOwner(userId, guestId)
        alt not exactly one owner or invalid uuid
            SH-->>GW: InvalidArgument
            GW-->>Client: 400 {error}
        else valid owner
            SH->>SH: clampPage (limit<=0 gives 20, >100 gives 100; offset<0 gives 0)
            SH->>SVC: GetAll(ctx, owner, limit, offset)
            SVC->>DB: ListLinksByOwner(userID, guestID, limit, offset)
            alt DB error
                DB-->>SVC: err
                SVC-->>SH: "list links: err"
                SH-->>GW: Internal "internal server error"
                GW-->>Client: 500 {error: Internal Server Error}
            else success
                DB-->>SVC: rows
                SVC->>SVC: toLink for each row (never nil slice)
                SVC-->>SH: []Link
                SH->>SH: toProto for each link
                SH-->>GW: ListLinksResponse
                GW->>GW: toLinkResponses
                GW-->>Client: 200 {data: [links]}
            end
        end
    end
```
