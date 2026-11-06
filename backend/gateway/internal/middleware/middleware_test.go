package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type mockTokenParser struct {
	parseFunc func(token string) (uuid.UUID, error)
}

func (m *mockTokenParser) ParseAccessToken(token string) (uuid.UUID, error) {
	if m.parseFunc != nil {
		return m.parseFunc(token)
	}
	return uuid.Nil, errors.New("invalid")
}

func TestAccessTokenMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	testUserID := uuid.New()

	t.Run("valid token", func(t *testing.T) {
		parser := &mockTokenParser{
			parseFunc: func(token string) (uuid.UUID, error) {
				assert.Equal(t, "valid.jwt.token", token)
				return testUserID, nil
			},
		}

		r := gin.New()
		r.Use(AccessTokenMiddleware(parser))
		r.GET("/test", func(c *gin.Context) {
			id, ok := UserID(c)
			assert.True(t, ok)
			assert.Equal(t, testUserID, id)
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer valid.jwt.token")
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("missing header", func(t *testing.T) {
		r := gin.New()
		r.Use(AccessTokenMiddleware(&mockTokenParser{}))
		r.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}