package user

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlcgen "aziz.dev/gateway/internal/postgres/sqlc"
	"aziz.dev/gateway/internal/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

// mockQuerierForHandler implements sqlcgen.Querier for handler tests.
type mockQuerierForHandler struct {
	sqlcgen.Querier
	createUserFunc func(ctx context.Context, arg sqlcgen.CreateUserParams) error
	findByIDFunc   func(ctx context.Context, id uuid.UUID) (sqlcgen.FindByIDRow, error)
}

func (m *mockQuerierForHandler) CreateUser(ctx context.Context, arg sqlcgen.CreateUserParams) error {
	if m.createUserFunc != nil {
		return m.createUserFunc(ctx, arg)
	}
	return nil
}

func (m *mockQuerierForHandler) FindByID(ctx context.Context, id uuid.UUID) (sqlcgen.FindByIDRow, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id)
	}
	return sqlcgen.FindByIDRow{}, pgx.ErrNoRows
}

// mockJWTServiceForHandler implements security.Service for handler tests.
type mockJWTServiceForHandler struct {
	security.Service
}

type mockGuestLinkManager struct {
	mergeFn func(ctx context.Context, userID, guestID uuid.UUID) (int32, error)
}

func (m *mockGuestLinkManager) MergeGuestLinks(ctx context.Context, userID, guestID uuid.UUID) (int32, error) {
	if m.mergeFn != nil {
		return m.mergeFn(ctx, userID, guestID)
	}
	return 0, nil
}

func TestUserHandler_Signup(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("valid signup returns 201", func(t *testing.T) {
		mq := &mockQuerierForHandler{
			createUserFunc: func(ctx context.Context, arg sqlcgen.CreateUserParams) error {
				return nil
			},
		}
		mg := &mockGuestLinkManager{}
		svc := NewService(mq, &mockJWTServiceForHandler{})
		h := NewHandler(svc, mg)

		r := gin.New()
		r.POST("/signup", h.Signup)

		payload, _ := json.Marshal(SignupRequest{
			Email:    "new@example.com",
			Password: "securepassword123",
		})
		req := httptest.NewRequest(http.MethodPost, "/signup", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("invalid request body returns 400", func(t *testing.T) {
		svc := NewService(&mockQuerierForHandler{}, &mockJWTServiceForHandler{})
		mg := &mockGuestLinkManager{}

		h := NewHandler(svc, mg)

		r := gin.New()
		r.POST("/signup", h.Signup)

		// Missing email and short password violating binding tags
		payload, _ := json.Marshal(map[string]string{"password": "short"})
		req := httptest.NewRequest(http.MethodPost, "/signup", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestUserHandler_Me(t *testing.T) {
	gin.SetMode(gin.TestMode)
	testUserID := uuid.New()

	t.Run("authenticated request returns user profile", func(t *testing.T) {
		mq := &mockQuerierForHandler{
			findByIDFunc: func(ctx context.Context, id uuid.UUID) (sqlcgen.FindByIDRow, error) {
				return sqlcgen.FindByIDRow{
					ID:        id,
					Email:     "me@example.com",
					IsActive:  true,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil
			},
		}
		svc := NewService(mq, &mockJWTServiceForHandler{})
		mg := &mockGuestLinkManager{}
		h := NewHandler(svc, mg)

		r := gin.New()
		// Simulate middleware setting the userID in context
		r.GET("/me", func(c *gin.Context) {
			c.Set("userID", testUserID)
			c.Next()
		}, h.Me)

		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "me@example.com")
	})
}
