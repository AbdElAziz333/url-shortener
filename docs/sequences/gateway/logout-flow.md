```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Logout)

    Client->>Router: POST /auth/logout
    Router->>Handler: Logout(c *gin.Context)
    
    Note over Handler: Clears refresh cookie by setting MaxAge to -1
    Handler->>Client: 200 OK (Cleared Cookie)
```