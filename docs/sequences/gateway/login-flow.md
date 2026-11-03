```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Login)
    participant Service as Service
    participant DB as Querier (sqlcgen)
    participant JWT as JWT Service

    Client->>Router: POST /auth/login (Credentials)
    Router->>Handler: Login(c *gin.Context)
    Handler->>Handler: ShouldBindJSON(&req)
    alt Invalid JSON
        Handler-->>Client: 400 Bad Request
    end

    Handler->>Service: Login(ctx, &req)
    Service->>DB: FindByEmail(ctx, r.Email)
    alt User not found
        DB-->>Service: pgx.ErrNoRows
        Service-->>Handler: ErrInvalidCredentials
        Handler-->>Client: 401 Unauthorized
    end

    Service->>Service: bcrypt.CompareHashAndPassword()
    alt Password Mismatch
        Service-->>Handler: ErrInvalidCredentials
        Handler-->>Client: 401 Unauthorized
    end

    alt Account Inactive
        Service-->>Handler: ErrInactiveAccount
        Handler-->>Client: 403 Forbidden
    end

    Service->>JWT: GenerateToken(user.ID)
    JWT-->>Service: token string
    Service-->>Handler: TokenPair{Token}
    
    Handler->>Client: 200 OK (Header: access_token, Cookie: refresh_token)
```