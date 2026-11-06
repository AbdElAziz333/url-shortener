package resolve

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockService is a mock implementation of the Service interface.
type MockService struct {
	mock.Mock
}

func (m *MockService) ResolveCode(ctx context.Context, code string) (*Dto, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Dto), args.Error(1)
}

func TestHandler_ResolveCode(f *testing.T) {
	gin.SetMode(gin.TestMode)

	f.Run("Success - Redirects to Original URL", func(t *testing.T) {
		svc := new(MockService)
		svc.On("ResolveCode", mock.Anything, "abc123").Return(&Dto{
			Code:        "abc123",
			OriginalURL: "https://example.com",
		}, nil)

		h := NewHandler(svc)

		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)
		r.GET("/:code", h.ResolveCode)
		c.Request, _ = http.NewRequest(http.MethodGet, "/abc123", nil)

		r.ServeHTTP(w, c.Request)

		assert.Equal(t, http.StatusFound, w.Code)
		assert.Equal(t, "https://example.com", w.Header().Get("Location"))
		svc.AssertExpectations(t)
	})

	f.Run("Bad Request - Missing Code", func(t *testing.T) {
		svc := new(MockService)
		h := NewHandler(svc)

		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)
		
		r.GET("/:code", h.ResolveCode)
		r.GET("/", h.ResolveCode)

		// Requesting with empty code parameter
		c.Request, _ = http.NewRequest(http.MethodGet, "/", nil)

		r.ServeHTTP(w, c.Request)

		// error:
		/*
		time="2026-11-06T09:23:17+02:00" level=error msg="Failed to resolve code" code=missing error="link not found"
--- FAIL: TestHandler_ResolveCode (0.00s)
    --- FAIL: TestHandler_ResolveCode/Bad_Request_-_Missing_Code (0.00s)
        handler_test.go:63: 
                Error Trace:    /home/aziz/workspace/projects/url-shortener/backend/redirect/internal/resolve/handler_test.go:63
                Error:          Not equal: 
                                expected: 400
                                actual  : 404
                Test:           TestHandler_ResolveCode/Bad_Request_-_Missing_Code
		*/
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "code is required")
		svc.AssertNotCalled(t, "ResolveCode")
	})

	f.Run("Gone - Link Inactive or Expired", func(t *testing.T) {
		svc := new(MockService)
		svc.On("ResolveCode", mock.Anything, "expired").Return(nil, ErrLinkInactive)

		h := NewHandler(svc)

		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)
		r.GET("/:code", h.ResolveCode)
		c.Request, _ = http.NewRequest(http.MethodGet, "/expired", nil)

		r.ServeHTTP(w, c.Request)

		assert.Equal(t, http.StatusGone, w.Code)
		assert.Contains(t, w.Body.String(), ErrLinkInactive.Error())
		svc.AssertExpectations(t)
	})

	f.Run("Not Found - Link Does Not Exist", func(t *testing.T) {
		svc := new(MockService)
		svc.On("ResolveCode", mock.Anything, "missing").Return(nil, ErrNotFound)

		h := NewHandler(svc)

		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)
		r.GET("/:code", h.ResolveCode)
		c.Request, _ = http.NewRequest(http.MethodGet, "/missing", nil)

		r.ServeHTTP(w, c.Request)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Contains(t, w.Body.String(), ErrNotFound.Error())
		svc.AssertExpectations(t)
	})
}