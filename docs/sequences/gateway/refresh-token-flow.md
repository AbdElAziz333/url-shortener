```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Refresh)
    participant Service as Service
    participant JWT as JWT Service
    participant Store as Refresh Store (Redis)
    participant DB as Querier (sqlcgen)

    Client->>Router: POST /auth/refresh (refresh_token cookie)
    Router->>Handler: Refresh(c *gin.Context)
    Handler->>Handler: c.Cookie(refresh_token)
    alt Cookie missing
        Handler-->>Client: 401 Unauthorized
    end

    Handler->>Service: Refresh(ctx, refreshToken)
    Service->>JWT: ConsumeRefreshToken(token)
    JWT->>JWT: parse(token, typeRefresh)
    alt Invalid/expired token
        JWT-->>Service: ErrInvalidToken
        Service-->>Handler: ErrInvalidToken
        Handler->>Handler: setRefreshCookie("", -1)
        Handler-->>Client: 401 Unauthorized
    end
    JWT->>Store: Consume(jti)
    alt Token already consumed/revoked
        Store-->>JWT: error
        JWT-->>Service: ErrInvalidToken
        Service-->>Handler: ErrInvalidToken
        Handler-->>Client: 401 Unauthorized
    end
    Store-->>JWT: userID
    JWT-->>Service: userID

    Service->>DB: FindByID(ctx, userID)
    alt User not found
        DB-->>Service: pgx.ErrNoRows
        Service-->>Handler: ErrInvalidToken
        Handler-->>Client: 401 Unauthorized
    else Account inactive
        DB-->>Service: user (is_active=false)
        Service-->>Handler: ErrInactiveAccount
        Handler-->>Client: 403 Forbidden
    end

    Service->>JWT: NewTokenPair(userID)
    JWT->>Store: Save(newJTI, userID, refreshExpiry)
    JWT-->>Service: TokenPair{AccessToken, RefreshToken}
    Service-->>Handler: TokenPair

    Handler->>Client: 200 OK (Header: access_token, Cookie: refresh_token)
```
