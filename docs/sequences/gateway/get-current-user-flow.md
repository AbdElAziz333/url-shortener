```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant MW as AccessTokenMiddleware
    participant Handler as Handler (Me)
    participant Service as Service
    participant DB as Querier (sqlcgen)

    Client->>Router: GET /me (Bearer Token / Cookie)
    Router->>MW: AccessTokenMiddleware
    MW-->>Router: Sets UserIDKey in Context
    Router->>Handler: Me(c *gin.Context)
    
    Handler->>Handler: c.Get(middleware.UserIDKey)
    alt Missing or Invalid User ID
        Handler-->>Client: 401 Unauthorized
    end

    Handler->>Handler: uuid.Parse(userIDStr)
    alt Invalid UUID Format
        Handler-->>Client: 401 Unauthorized
    end

    Handler->>Service: Me(ctx, id)
    Service->>DB: FindByID(ctx, id)
    alt User not found
        DB-->>Service: pgx.ErrNoRows
        Service-->>Handler: ErrInvalidCredentials
        Handler-->>Client: 401 Unauthorized
    end

    DB-->>Service: user row data
    Service-->>Handler: FindByIDRow
    Handler-->>Client: 200 OK (JSON Data)
```