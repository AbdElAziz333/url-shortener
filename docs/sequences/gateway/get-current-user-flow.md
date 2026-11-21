```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant MW as AccessTokenMiddleware
    participant Handler as Handler (Me)
    participant Service as Service
    participant DB as Querier (sqlcgen)

    Client->>Router: GET /auth/me (Bearer Token)
    Router->>MW: AccessTokenMiddleware(tokens)
    MW->>MW: Parse Authorization header
    alt Missing or invalid Bearer token
        MW-->>Client: 401 Unauthorized
    else Valid token
        MW->>MW: ParseAccessToken(token) -> userID
        MW->>MW: c.Set("userID", userID)
        MW->>Router: next()
        Router->>Handler: Me(c *gin.Context)

        Handler->>Handler: middleware.UserID(c)
        alt Missing user ID in context
            Handler-->>Client: 401 Unauthorized
        end

        Handler->>Service: Me(ctx, id)
        Service->>DB: FindByID(ctx, id)
        alt User not found
            DB-->>Service: pgx.ErrNoRows
            Service-->>Handler: ErrInvalidCredentials
            Handler-->>Client: 401 Unauthorized
        else Database error
            DB-->>Service: error
            Service-->>Handler: error
            Handler-->>Client: 500 Internal Server Error
        else Success
            DB-->>Service: FindByIDRow
            Service-->>Handler: *FindByIDRow
            Handler-->>Client: 200 OK {data: user}
        end
    end
```
