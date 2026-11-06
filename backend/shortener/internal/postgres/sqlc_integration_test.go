package postgres

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/shortener/internal/postgres/sqlc"
	"aziz.dev/shortener/internal/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqlcQueries_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()
	pool := testutil.NewPostgres(t, ctx)

	// Run schema creation with default gen_random_uuid() for id
	_, err := pool.Exec(ctx, `
        CREATE TABLE link (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            user_id UUID NOT NULL,
            code TEXT NOT NULL UNIQUE,
            original_url TEXT NOT NULL,
            expires_at TIMESTAMPTZ,
            is_active BOOLEAN NOT NULL DEFAULT TRUE,
            created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP(0)
        );
    `)
	require.NoError(t, err)

	queries := sqlcgen.New(pool)
	userID := uuid.New()
	code := "sampleCode"
	originalUrl := "http://example.com"
	expiry := time.Now().AddDate(0, 0, 1).UTC().Truncate(time.Microsecond)

	// 1. Test CreateLink
	created, err := queries.CreateLink(ctx, sqlcgen.CreateLinkParams{
		UserID:      userID,
		Code:        code,
		OriginalUrl: originalUrl,
		ExpiresAt:   &expiry,
	})
	require.NoError(t, err)
	assert.Equal(t, code, created.Code)
	assert.Equal(t, originalUrl, created.OriginalUrl)
	assert.True(t, created.IsActive)

	// 2. Test ListLinksByUser
	links, err := queries.ListLinksByUser(ctx, sqlcgen.ListLinksByUserParams{
		UserID: userID,
		Offset: 0,
		Limit:  10,
	})
	require.NoError(t, err)
	require.Len(t, links, 1)
	assert.Equal(t, userID, links[0].UserID)
	assert.Equal(t, code, links[0].Code)

	// 3. Test GetLinkByCode
	sa, err := queries.GetLinkByCode(ctx, sqlcgen.GetLinkByCodeParams{
		UserID: userID,
		Code:   code,
	})
	require.NoError(t, err)
	assert.Equal(t, created.ID, sa.ID)
	assert.Equal(t, code, sa.Code)

	// 4. Test GetActiveLinkByCode
	ourl, err := queries.GetActiveLinkByCode(ctx, code)
	require.NoError(t, err)
	assert.Equal(t, originalUrl, ourl)

	// 5. Test UpdateLinkExpiry
	newExpiry := expiry.AddDate(0, 0, 1)
	l, err := queries.UpdateLinkExpiry(ctx, sqlcgen.UpdateLinkExpiryParams{
		Code:      code,
		UserID:    userID,
		ExpiresAt: &newExpiry,
	})
	require.NoError(t, err)
	require.NotNil(t, l.ExpiresAt)
	assert.Equal(t, newExpiry.Unix(), l.ExpiresAt.Unix())

	// 6. Test DeactivateLink
	ra, err := queries.DeactivateLink(ctx, sqlcgen.DeactivateLinkParams{
		Code:   code,
		UserID: userID,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), ra)
}