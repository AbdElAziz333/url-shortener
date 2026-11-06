package security

import (
	"context"
	"testing"
	"time"

	"aziz.dev/gateway/internal/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisRefreshStore_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()
	rdb := testutil.NewRedisContainer(t, ctx)
	store := NewRefreshStore(rdb)

	jti := uuid.NewString()
	userID := uuid.New()

	// 1. Save Refresh Token
	err := store.Save(ctx, jti, userID, time.Minute)
	require.NoError(t, err)

	// 2. Consume Refresh Token successfully (atomicity check via GetDel)
	owner, err := store.Consume(ctx, jti)
	require.NoError(t, err)
	assert.Equal(t, userID, owner)

	// 3. Trying to consume again should fail (token already used / revoked)
	_, err = store.Consume(ctx, jti)
	assert.ErrorIs(t, err, ErrInvalidToken)
}