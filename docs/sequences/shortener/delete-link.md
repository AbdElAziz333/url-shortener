```mermaid
sequenceDiagram
    actor Client
    participant MW as AccessTokenMiddleware
    participant GW as Gateway Handler (Gin)
    participant SH as Shortener gRPC Server
    participant SVC as Link Service
    participant DB as Querier (Postgres)

    Client->>MW: DELETE /shortener/api/links/:code
    alt token missing or invalid
        MW-->>Client: 401
    else token valid
        MW->>MW: c.Set(UserIDKey, userID)
        MW->>GW: next()
        GW->>SH: gRPC DeleteLink(userId, code)
        SH->>SH: parseUserID(userId)
        alt invalid uuid
            SH-->>GW: InvalidArgument "invalid user id"
            GW-->>Client: 400 {error: invalid user id}
        else valid uuid
            SH->>SVC: Delete(ctx, userID, code)
            SVC->>DB: DeactivateLink(code, userID) (soft delete)
            alt DB error
                DB-->>SVC: err
                SVC-->>SH: "delete link: err"
                Note over SH: does NOT use toStatus here,<br/>every error becomes InvalidArgument
                SH-->>GW: InvalidArgument (raw error message)
                GW-->>Client: 400 {error: delete link: err}
            else 0 rows affected
                DB-->>SVC: n = 0
                SVC-->>SH: ErrNotFound
                Note over SH: same issue, NotFound becomes InvalidArgument
                SH-->>GW: InvalidArgument "link not found"
                GW-->>Client: 400 {error: link not found}
            else 1 row affected
                DB-->>SVC: n = 1
                SVC-->>SH: nil
                SH-->>GW: emptypb.Empty
                GW-->>Client: 200 {message: successfully deleted link}
            end
        end
    end
```