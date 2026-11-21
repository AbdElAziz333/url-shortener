```mermaid
flowchart LR
    Client --> Gateway
    Client --> Redirect

    Gateway -->|gRPC| Shortener
    Gateway --> PostgreSQL[(PostgreSQL<br/>users)]
    Gateway --> Redis[(Redis<br/>refresh tokens)]

    Shortener --> PostgreSQL2[(PostgreSQL<br/>links)]
    Redirect --> PostgreSQL2
```
