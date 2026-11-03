```mermaid
sequenceDiagram
    actor Client
    participant MW as AccessTokenMiddleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: GET /shortener/api/links?limit=&offset=
    alt token missing or invalid
        MW-->>Client: 401
    else token valid
        MW->>MW: c.Set(UserIDKey, userID)
        MW->>GW: next()
        GW->>GW: Atoi(limit, default 20) and Atoi(offset, default 0)<br/>parse errors are ignored
        GW->>SH: gRPC ListLinks(userId, limit, offset)
        SH->>SH: parseUserID(userId)
        alt invalid uuid
            SH-->>GW: InvalidArgument "invalid user id"
            GW->>GW: writeGRPCError (InvalidArgument to 400)
            GW-->>Client: 400 {error: invalid user id}
        else valid uuid
            SH->>SH: clamp limit (<=0 gives 20, >100 gives 100)<br/>offset < 0 gives 0
            SH->>SVC: GetAll(ctx, userID, limit, offset)
            SVC->>DB: ListLinksByUser(userID, limit, offset)
            alt DB error
                DB-->>SVC: err
                SVC-->>SH: "list links: err"
                SH->>SH: toStatus (default branch): log error
                SH-->>GW: Internal "internal server error"
                GW->>GW: writeGRPCError: log error, generic message
                GW-->>Client: 500 {error: Internal Server Error}
            else success
                DB-->>SVC: rows
                SVC->>SVC: toLink for each row (never nil slice)
                SVC-->>SH: []Link
                SH->>SH: toProto for each link
                SH-->>GW: ListLinksResponse
                GW->>GW: linksToJSON
                GW-->>Client: 200 {data: [links]}
            end
        end
    end
```