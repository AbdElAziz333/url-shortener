package security

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RefreshStore tracks which refresh tokens are still valid.
type RefreshStore interface {
	Save(ctx context.Context, jti string, userID uuid.UUID, ttl time.Duration) error
	// Consume atomically removes jti and returns its owner, so a token can only be used once.
	Consume(ctx context.Context, jti string) (uuid.UUID, error)
	Delete(ctx context.Context, jti string) error
}

type redisRefreshStore struct {
	rdb *redis.Client
}

func NewRefreshStore(rdb *redis.Client) RefreshStore {
	return &redisRefreshStore{rdb: rdb}
}

func refreshKey(jti string) string {
	return "refresh:" + jti
}

func (s *redisRefreshStore) Save(ctx context.Context, jti string, userID uuid.UUID, ttl time.Duration) error {
	if err := s.rdb.Set(ctx, refreshKey(jti), userID.String(), ttl).Err(); err != nil {
		return fmt.Errorf("save refresh token: %w", err)
	}
	
	return nil
}

func (s *redisRefreshStore) Consume(ctx context.Context, jti string) (uuid.UUID, error) {
	val, err := s.rdb.GetDel(ctx, refreshKey(jti)).Result() // needs Redis >= 6.2
	if errors.Is(err, redis.Nil) {
		return uuid.Nil, ErrInvalidToken // unknown, expired, already used or revoked
	}

	if err != nil {
		return uuid.Nil, fmt.Errorf("consume refresh token: %w", err)
	}

	id, err := uuid.Parse(val)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse stored user id: %w", err)
	}

	return id, nil
}

func (s *redisRefreshStore) Delete(ctx context.Context, jti string) error {
	if err := s.rdb.Del(ctx, refreshKey(jti)).Err(); err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}

	return nil
}