package grpcclient

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandler_RequireUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("missing user id in context aborts with 401", func(t *testing.T) {
		r := gin.New()
		// No middleware injecting user ID
		r.GET("/links", func(c *gin.Context) {
			// We test the handler behavior when user context is missing
			// Using an unauthenticated router route calling ListLinks
			h := NewHandler(nil)
			h.ListLinks(c)
		})

		req := httptest.NewRequest(http.MethodGet, "/links", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}