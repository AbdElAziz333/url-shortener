package user

import (
	"time"

	"github.com/google/uuid"
)

type LoginRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type SignupRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type Dto struct {
	ID           uuid.UUID
	Email        string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
