package user

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/gateway/internal/postgres/sqlc"
	"aziz.dev/gateway/internal/security"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

// --- Mocks ---

type mockQuerier struct {
	sqlcgen.Querier
	createUserFunc  func(ctx context.Context, arg sqlcgen.CreateUserParams) error
	findByEmailFunc func(ctx context.Context, email string) (sqlcgen.User, error)
	findByIDFunc    func(ctx context.Context, id uuid.UUID) (sqlcgen.FindByIDRow, error)
}

func (m *mockQuerier) CreateUser(ctx context.Context, arg sqlcgen.CreateUserParams) error {
	if m.createUserFunc != nil {
		return m.createUserFunc(ctx, arg)
	}
	return nil
}

func (m *mockQuerier) FindByEmail(ctx context.Context, email string) (sqlcgen.User, error) {
	if m.findByEmailFunc != nil {
		return m.findByEmailFunc(ctx, email)
	}
	return sqlcgen.User{}, pgx.ErrNoRows
}

func (m *mockQuerier) FindByID(ctx context.Context, id uuid.UUID) (sqlcgen.FindByIDRow, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id)
	}
	return sqlcgen.FindByIDRow{}, pgx.ErrNoRows
}

type mockJWTService struct {
	security.Service
	newTokenPairFunc        func(ctx context.Context, userID uuid.UUID) (*security.TokenPair, error)
	consumeRefreshTokenFunc func(ctx context.Context, token string) (uuid.UUID, error)
	revokeRefreshTokenFunc  func(ctx context.Context, token string) error
}

func (m *mockJWTService) NewTokenPair(ctx context.Context, userID uuid.UUID) (*security.TokenPair, error) {
	if m.newTokenPairFunc != nil {
		return m.newTokenPairFunc(ctx, userID)
	}
	return &security.TokenPair{
		AccessToken:  "mock_access_token",
		RefreshToken: "mock_refresh_token",
		RefreshTTL:   time.Hour,
	}, nil
}

// --- Service Tests ---

func TestUserService_Signup(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		var capturedArg sqlcgen.CreateUserParams
		mq := &mockQuerier{
			createUserFunc: func(ctx context.Context, arg sqlcgen.CreateUserParams) error {
				capturedArg = arg
				return nil
			},
		}

		svc := NewService(mq, &mockJWTService{})
		err := svc.Signup(ctx, &SignupRequest{
			Email:    "test@example.com",
			Password: "securepassword123",
		})

		require.NoError(t, err)
		assert.Equal(t, "test@example.com", capturedArg.Email)
		assert.True(t, capturedArg.IsActive)
		
		// Verify password was securely hashed with bcrypt
		err = bcrypt.CompareHashAndPassword([]byte(capturedArg.PasswordHash), []byte("securepassword123"))
		assert.NoError(t, err)
	})

	t.Run("email unique constraint violation", func(t *testing.T) {
		mq := &mockQuerier{
			createUserFunc: func(ctx context.Context, arg sqlcgen.CreateUserParams) error {
				return &pgconn.PgError{Code: "23505"} // PostgreSQL unique violation code
			},
		}

		svc := NewService(mq, &mockJWTService{})
		err := svc.Signup(ctx, &SignupRequest{
			Email:    "existing@example.com",
			Password: "securepassword123",
		})

		assert.ErrorIs(t, err, ErrEmailTaken)
	})
}

func TestUserService_Login(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)

	t.Run("success", func(t *testing.T) {
		mq := &mockQuerier{
			findByEmailFunc: func(ctx context.Context, email string) (sqlcgen.User, error) {
				return sqlcgen.User{
					ID:           userID,
					Email:        email,
					PasswordHash: string(hashedPassword),
					IsActive:     true,
				}, nil
			},
		}
		mj := &mockJWTService{
			newTokenPairFunc: func(ctx context.Context, id uuid.UUID) (*security.TokenPair, error) {
				assert.Equal(t, userID, id)
				return &security.TokenPair{AccessToken: "access", RefreshToken: "refresh", RefreshTTL: time.Hour}, nil
			},
		}

		svc := NewService(mq, mj)
		tokens, id, err := svc.Login(ctx, &LoginRequest{
			Email:    "test@example.com",
			Password: "correctpassword",
		})

		require.NoError(t, err)
		assert.NotNil(t, id)
		assert.NotNil(t, tokens)
		assert.Equal(t, "access", tokens.AccessToken)
	})

	t.Run("invalid password", func(t *testing.T) {
		mq := &mockQuerier{
			findByEmailFunc: func(ctx context.Context, email string) (sqlcgen.User, error) {
				return sqlcgen.User{
					ID:           userID,
					Email:        email,
					PasswordHash: string(hashedPassword),
					IsActive:     true,
				}, nil
			},
		}

		svc := NewService(mq, &mockJWTService{})
		tokens, id, err := svc.Login(ctx, &LoginRequest{
			Email:    "test@example.com",
			Password: "wrongpassword",
		})

		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.NotNil(t, id)
		assert.Nil(t, tokens)
	})

	t.Run("inactive account", func(t *testing.T) {
		mq := &mockQuerier{
			findByEmailFunc: func(ctx context.Context, email string) (sqlcgen.User, error) {
				return sqlcgen.User{
					ID:           userID,
					Email:        email,
					PasswordHash: string(hashedPassword),
					IsActive:     false,
				}, nil
			},
		}

		svc := NewService(mq, &mockJWTService{})
		tokens, id, err := svc.Login(ctx, &LoginRequest{
			Email:    "test@example.com",
			Password: "correctpassword",
		})

		assert.ErrorIs(t, err, ErrInactiveAccount)
		assert.Nil(t, tokens)
		assert.NotNil(t, id)
	})
}