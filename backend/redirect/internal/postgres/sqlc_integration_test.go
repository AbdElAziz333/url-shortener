package postgres

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"aziz.dev/pkg/testutil/pgtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqlcQueries_Redirect(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := pgtest.New(t, ctx)
	pgtest.ApplyMigrations(t, ctx, pool, "../../../migrations/shortener")
	q := sqlcgen.New(pool)

	insert := func(code string, expires *time.Time, maxClicks *int32, active bool) {
		t.Helper()
		_, err := pool.Exec(ctx, `
			INSERT INTO link (user_id, code, original_url, expires_at, max_clicks, is_active)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)`,
			code, "https://example.com/"+code, expires, maxClicks, active)
		require.NoError(t, err)
	}

	future := time.Now().Add(48 * time.Hour)
	past := time.Now().Add(-time.Hour)
	one := int32(1)

	insert("activelink", &future, nil, true)
	insert("inactivelink", &future, nil, false)
	insert("expiredlink", &past, nil, true)
	insert("onceonly", nil, &one, true)

	t.Run("FindByCode returns active link", func(t *testing.T) {
		link, err := q.FindByCode(ctx, "activelink")
		require.NoError(t, err)
		assert.Equal(t, "activelink", link.Code)
	})

	t.Run("FindByCode ignores inactive link", func(t *testing.T) {
		_, err := q.FindByCode(ctx, "inactivelink")
		assert.Error(t, err)
	})

	t.Run("Increment resolves active link", func(t *testing.T) {
		url, err := q.IncrementClickAndResolve(ctx, "activelink")
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/activelink", url)
	})

	t.Run("Increment rejects expired link", func(t *testing.T) {
		_, err := q.IncrementClickAndResolve(ctx, "expiredlink")
		assert.Error(t, err)
	})

	t.Run("Link deactivates after reaching max_clicks", func(t *testing.T) {
		_, err := q.IncrementClickAndResolve(ctx, "onceonly")
		require.NoError(t, err) // the last allowed click still resolves

		_, err = q.IncrementClickAndResolve(ctx, "onceonly")
		assert.Error(t, err) // the next one is rejected
	})
}