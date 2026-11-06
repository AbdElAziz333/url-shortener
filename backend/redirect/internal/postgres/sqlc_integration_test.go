package postgres

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"aziz.dev/redirect/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqlcQueries_FindByCode(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()
	dbPool := testutil.NewPostgres(t, ctx)
	defer dbPool.Close()
	
	_, err := dbPool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS link (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID,
			code VARCHAR(255) UNIQUE NOT NULL,
			original_url TEXT NOT NULL,
			expires_at TIMESTAMP NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		);
	`)
	require.NoError(t, err)

	queries := sqlcgen.New(dbPool)

	// Insert test data
	expiry := time.Now().Add(48 * time.Hour)
	_, err = dbPool.Exec(ctx, `
		INSERT INTO link (code, original_url, expires_at, is_active)
		VALUES ($1, $2, $3, $4)
	`, "testcode", "https://sqlc-test.com", expiry, true)
	require.NoError(t, err)

	t.Run("Successfully finds active code", func(t *testing.T) {
		link, err := queries.FindByCode(ctx, "testcode")
		assert.NoError(t, err)
		assert.Equal(t, "testcode", link.Code)
		assert.Equal(t, "https://sqlc-test.com", link.OriginalUrl)
		assert.True(t, link.IsActive)
	})

	t.Run("Does not return inactive or non-existent code", func(t *testing.T) {
		// Insert inactive link
		_, err = dbPool.Exec(ctx, `
			INSERT INTO link (code, original_url, expires_at, is_active)
			VALUES ($1, $2, $3, $4)
		`, "inactivecode", "https://inactive.com", expiry, false)
		require.NoError(t, err)

		// Try to find inactive code via FindByCode (which filters by is_active = true)
		_, err = queries.FindByCode(ctx, "inactivecode")
		assert.Error(t, err)
	})
}