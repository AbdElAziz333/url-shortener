package postgres

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/shortener/internal/postgres/sqlc"
	"aziz.dev/pkg/testutil/pgtest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqlcQueries_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := pgtest.New(t, ctx)

	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS link (
			id UUID NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID,
			guest_id UUID,
			code VARCHAR(50) NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9_-]{4,50}$'),
			original_url TEXT NOT NULL,
			expires_at TIMESTAMPTZ,
			description TEXT,
			last_accessed_at TIMESTAMPTZ,
			max_clicks INT CHECK (max_clicks IS NULL OR max_clicks > 0),
			click_count INT NOT NULL DEFAULT 0 CHECK (click_count >= 0),
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT link_owner_check CHECK (num_nonnulls(user_id, guest_id) = 1)
		);
    `)
	require.NoError(t, err)

	queries := sqlcgen.New(pool)
	userID := uuid.New()
	code := "sample-code"
	originalUrl := "http://example.com"
	expiry := time.Now().AddDate(0, 0, 1).UTC().Truncate(time.Microsecond)

	created, err := queries.CreateLink(ctx, sqlcgen.CreateLinkParams{
		UserID:      &userID,
		GuestID:     nil,
		Code:        code,
		OriginalUrl: originalUrl,
		ExpiresAt:   &expiry,
	})
	require.NoError(t, err)
	assert.Equal(t, code, created.Code)
	assert.Equal(t, originalUrl, created.OriginalUrl)
	assert.True(t, created.IsActive)
	require.NotNil(t, created.UserID)
	assert.Equal(t, userID, *created.UserID)

	links, err := queries.ListLinksByOwner(ctx, sqlcgen.ListLinksByOwnerParams{
		UserID:  &userID,
		GuestID: nil,
		Offset:  0,
		Limit:   10,
	})
	require.NoError(t, err)
	require.Len(t, links, 1)
	require.NotNil(t, links[0].UserID)
	assert.Equal(t, userID, *links[0].UserID)
	assert.Equal(t, code, links[0].Code)

	sa, err := queries.GetLinkByCode(ctx, sqlcgen.GetLinkByCodeParams{
		UserID:  &userID,
		GuestID: nil,
		Code:    code,
	})
	require.NoError(t, err)
	assert.Equal(t, created.ID, sa.ID)
	assert.Equal(t, code, sa.Code)

	newExpiry := expiry.AddDate(0, 0, 1)
	l, err := queries.UpdateLink(ctx, sqlcgen.UpdateLinkParams{
		Code:      code,
		UserID:    &userID,
		GuestID:   nil,
		ExpiresAt: &newExpiry,
	})
	require.NoError(t, err)
	require.NotNil(t, l.ExpiresAt)
	assert.Equal(t, newExpiry.Unix(), l.ExpiresAt.Unix())

	ra, err := queries.DeactivateLink(ctx, sqlcgen.DeactivateLinkParams{
		Code:    code,
		UserID:  &userID,
		GuestID: nil,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), ra)
}
