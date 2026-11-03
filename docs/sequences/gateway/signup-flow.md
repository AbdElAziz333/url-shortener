```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Signup)
    participant Service as Service
    participant DB as Querier (sqlcgen)

    Client->>Router: POST /auth/signup (JSON payload)
    Router->>Handler: Signup(c *gin.Context)
    Handler->>Handler: ShouldBindJSON(&req)
    alt Invalid JSON
        Handler-->>Client: 400 Bad Request
    end
    
    Handler->>Service: Signup(ctx, &req)
    Service->>DB: FindByEmail(ctx, r.Email)
    alt Email already exists
        DB-->>Service: user record found
        Service-->>Handler: ErrEmailTaken
        Handler-->>Client: 409 Conflict
    else Database error
        DB-->>Service: error
        Service-->>Handler: error
        Handler-->>Client: 500 Internal Server Error
    end

    Service->>Service: bcrypt.GenerateFromPassword()
    Service->>DB: CreateUser(ctx, CreateUserParams)
    DB-->>Service: success
    Service-->>Handler: nil
    Handler-->>Client: 201 Created
```