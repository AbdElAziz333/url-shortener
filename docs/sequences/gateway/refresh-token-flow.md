```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Router as Gin Router
    participant Handler as Handler (Refresh)
    participant Service as Service

    Client->>Router: POST /auth/refresh (Refresh Cookie)
    Router->>Handler: Refresh(c *gin.Context)
    Handler->>Service: Refresh(ctx)
    
    Note over Service: Currently returns ErrNotImplemented
    Service-->>Handler: ErrNotImplemented
    Handler->>Client: 501 Not Implemented
```