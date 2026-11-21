```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Logout)
    participant Service as Service
    participant JWT as JWT Service
    participant Store as Refresh Store (Redis)

    Client->>Router: POST /auth/logout (refresh_token cookie)
    Router->>Handler: Logout(c *gin.Context)
    Handler->>Handler: c.Cookie(refresh_token)

    alt Cookie present
        Handler->>Service: Logout(ctx, refreshToken)
        Service->>JWT: RevokeRefreshToken(token)
        JWT->>JWT: parse(token, typeRefresh)
        alt Invalid token
            JWT-->>Service: ErrInvalidToken
            Service-->>Handler: nil (not an error: already logged out)
        else Valid token
            JWT->>Store: Delete(jti)
            Store-->>JWT: ok
            JWT-->>Service: nil
            Service-->>Handler: nil
        end
    end

    Handler->>Handler: setRefreshCookie("", -1)
    Handler-->>Client: 200 OK (cleared cookie)
```
