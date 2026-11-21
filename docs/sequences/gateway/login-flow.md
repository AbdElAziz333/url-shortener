```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Login)
    participant Service as Service
    participant DB as Querier (sqlcgen)
    participant JWT as JWT Service
    participant Merger as GuestLinkMerger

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

    Service->>JWT: NewTokenPair(user.ID)
    JWT-->>Service: TokenPair{AccessToken, RefreshToken}
    Service-->>Handler: TokenPair, userID

    Handler->>Handler: mergeGuestLinks(userID)
    alt Guest cookie present
        Handler->>Merger: MergeGuestLinks(userID, guestID)
        Merger-->>Handler: merged count
        Handler->>Handler: ClearGuestCookie()
    end

    Handler->>Client: 200 OK (Header: access_token, Cookie: refresh_token)
```
