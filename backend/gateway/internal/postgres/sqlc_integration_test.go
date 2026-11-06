package postgres

import (
	"context"
	"testing"

	sqlcgen "aziz.dev/gateway/internal/postgres/sqlc"
	"aziz.dev/gateway/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqlcQueries_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()
	pool := testutil.NewPostgres(t, ctx)

	// Run bare minimum schema creation for users table
	_, err := pool.Exec(ctx, `
		CREATE TABLE users (
			id UUID NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(254) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP(0),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP(0)
		);
	`)
	require.NoError(t, err)

	queries := sqlcgen.New(pool)

	// Test CreateUser
	err = queries.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        "integration@example.com",
		PasswordHash: "hashed_pass",
		IsActive:     true,
	})
	require.NoError(t, err)

	// Test FindByEmail
	user, err := queries.FindByEmail(ctx, "integration@example.com")
	require.NoError(t, err)
	assert.Equal(t, "integration@example.com", user.Email)

	// Test FindByID
	userID := user.ID;

	row, err := queries.FindByID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, userID, row.ID)
	assert.Equal(t, "integration@example.com", row.Email)
}