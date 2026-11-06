package resolve

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	redisApi "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockQuerier is a mock implementation of sqlcgen.Querier
type MockQuerier struct {
	mock.Mock
}

func (m *MockQuerier) FindByCode(ctx context.Context, code string) (sqlcgen.Link, error) {
	args := m.Called(ctx, code)
	return args.Get(0).(sqlcgen.Link), args.Error(1)
}

func TestService_ResolveCode(t *testing.T) {
	ctx := context.Background()

	// Setup Miniredis mock client
	mr, err := miniredis.Run()
	assert.NoError(t, err)
	defer mr.Close()

	redisClient := redisApi.NewClient(&redisApi.Options{
		Addr: mr.Addr(),
	})

	t.Run("Cache Hit", func(t *testing.T) {
		mr.FlushAll()
		mr.Set("mycode", "https://cached-url.com")

		querier := new(MockQuerier)
		svc := NewService(querier, redisClient)

		dto, err := svc.ResolveCode(ctx, "mycode")
		assert.NoError(t, err)
		assert.NotNil(t, dto)
		assert.Equal(t, "mycode", dto.Code)
		assert.Equal(t, "https://cached-url.com", dto.OriginalURL)

		querier.AssertNotCalled(t, "FindByCode")
	})

	t.Run("Cache Miss - DB Hit and Write-back", func(t *testing.T) {
		mr.FlushAll()
		futureExpiry := time.Now().Add(24 * time.Hour)

		querier := new(MockQuerier)
		querier.On("FindByCode", ctx, "dbcode").Return(sqlcgen.Link{
			ID:          uuid.New(),
			Code:        "dbcode",
			OriginalUrl: "https://db-url.com",
			ExpiresAt:   futureExpiry,
			IsActive:    true,
		}, nil)

		svc := NewService(querier, redisClient)

		dto, err := svc.ResolveCode(ctx, "dbcode")
		assert.NoError(t, err)
		assert.NotNil(t, dto)
		assert.Equal(t, "dbcode", dto.Code)
		assert.Equal(t, "https://db-url.com", dto.OriginalURL)

		// Verify cache write-back happened
		val, err := mr.Get("dbcode")
		assert.NoError(t, err)
		assert.Equal(t, "https://db-url.com", val)

		querier.AssertExpectations(t)
	})

	t.Run("Not Found in Database", func(t *testing.T) {
		mr.FlushAll()

		querier := new(MockQuerier)
		querier.On("FindByCode", ctx, "notfound").Return(sqlcgen.Link{}, pgx.ErrNoRows)

		svc := NewService(querier, redisClient)

		dto, err := svc.ResolveCode(ctx, "notfound")
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Nil(t, dto)

		querier.AssertExpectations(t)
	})

	t.Run("Link Inactive or Expired", func(t *testing.T) {
		mr.FlushAll()
		pastExpiry := time.Now().Add(-24 * time.Hour)

		querier := new(MockQuerier)
		querier.On("FindByCode", ctx, "expiredcode").Return(sqlcgen.Link{
			ID:          uuid.New(),
			Code:        "expiredcode",
			OriginalUrl: "https://expired-url.com",
			ExpiresAt:   pastExpiry,
			IsActive:    true,
		}, nil)

		svc := NewService(querier, redisClient)

		dto, err := svc.ResolveCode(ctx, "expiredcode")
		assert.ErrorIs(t, err, ErrLinkInactive)
		assert.Nil(t, dto)

		querier.AssertExpectations(t)
	})
}