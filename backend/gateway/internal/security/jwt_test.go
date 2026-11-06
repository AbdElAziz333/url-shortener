package security

import (
	"context"
	"testing"
	"time"

	"aziz.dev/gateway/internal/config"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRefreshStore struct {
	RefreshStore
	saveFunc    func(ctx context.Context, jti string, userID uuid.UUID, ttl time.Duration) error
	consumeFunc func(ctx context.Context, jti string) (uuid.UUID, error)
	deleteFunc  func(ctx context.Context, jti string) error
}

func (m *mockRefreshStore) Save(ctx context.Context, jti string, userID uuid.UUID, ttl time.Duration) error {
	if m.saveFunc != nil {
		return m.saveFunc(ctx, jti, userID, ttl)
	}
	return nil
}

func (m *mockRefreshStore) Consume(ctx context.Context, jti string) (uuid.UUID, error) {
	if m.consumeFunc != nil {
		return m.consumeFunc(ctx, jti)
	}
	return uuid.Nil, nil
}

func TestJWTService_TokenLifecycle(t *testing.T) {
	ctx := context.Background()
	cfg := &config.JWTConfig{
		Secret:        []byte("super-secret-key-that-is-at-least-thirty-two-bytes-long"),
		AccessExpiry:  15 * time.Minute,
		RefreshExpiry: 24 * time.Hour,
	}

	userID := uuid.New()
	var savedJTI string
	store := &mockRefreshStore{
		saveFunc: func(ctx context.Context, jti string, id uuid.UUID, ttl time.Duration) error {
			savedJTI = jti
			assert.Equal(t, userID, id)
			return nil
		},
		consumeFunc: func(ctx context.Context, jti string) (uuid.UUID, error) {
			assert.Equal(t, savedJTI, jti)
			return userID, nil
		},
	}

	svc, err := NewService(cfg, store)
	require.NoError(t, err)

	// 1. Generate Token Pair
	pair, err := svc.NewTokenPair(ctx, userID)
	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)

	// 2. Parse Access Token
	parsedUserID, err := svc.ParseAccessToken(pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, userID, parsedUserID)

	// 3. Consume Refresh Token
	consumedID, err := svc.ConsumeRefreshToken(ctx, pair.RefreshToken)
	require.NoError(t, err)
	assert.Equal(t, userID, consumedID)
}

func TestJWTService_ValidationErrors(t *testing.T) {
	cfg := &config.JWTConfig{
		Secret:        []byte("super-secret-key-that-is-at-least-thirty-two-bytes-long"),
		AccessExpiry:  15 * time.Minute,
		RefreshExpiry: 24 * time.Hour,
	}
	svc, err := NewService(cfg, &mockRefreshStore{})
	require.NoError(t, err)

	// Invalid signature or malformed token
	_, err = svc.ParseAccessToken("invalid.jwt.token")
	assert.ErrorIs(t, err, ErrInvalidToken)
}