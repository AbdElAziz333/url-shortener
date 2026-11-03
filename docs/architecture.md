```mermaid
flowchart LR
    Client --> Gateway --> Shortener --> PostgreSQL
    
    Client --> Redirect --> Redis
```