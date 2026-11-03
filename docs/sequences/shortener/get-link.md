```mermaid
sequenceDiagram
    actor Client
    participant MW as AccessTokenMiddleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: GET /shortener/api/links/:code
    alt token missing or invalid
        MW-->>Client: 401
    else token valid
        MW->>MW: c.Set(UserIDKey, userID)
        MW->>GW: next()
        GW->>SH: gRPC GetLink(userId, code)
        SH->>SH: parseUserID(userId)
        alt invalid uuid
            SH-->>GW: InvalidArgument "invalid user id"
            GW-->>Client: 400 {error: invalid user id}
        else valid uuid
            SH->>SVC: Get(ctx, userID, code)
            SVC->>DB: GetLinkByCode(code, userID)
            alt pgx.ErrNoRows
                DB-->>SVC: ErrNoRows
                SVC->>SVC: wrapErr maps to ErrNotFound
                SVC-->>SH: ErrNotFound
                SH-->>GW: NotFound "link not found"
                GW->>GW: writeGRPCError (NotFound to 404)
                GW-->>Client: 404 {error: link not found}
            else other DB error
                DB-->>SVC: err
                SVC-->>SH: "get link: err"
                SH->>SH: toStatus (default branch): log error
                SH-->>GW: Internal "internal server error"
                GW->>GW: writeGRPCError: log error, generic message
                GW-->>Client: 500 {error: Internal Server Error}
            else found
                DB-->>SVC: row
                SVC-->>SH: *Link
                SH->>SH: toProto (expires_at only set if non-zero)
                SH-->>GW: GetLinkResponse
                GW->>GW: linkToJSON
                GW-->>Client: 200 {data: link}
            end
        end
    end
```