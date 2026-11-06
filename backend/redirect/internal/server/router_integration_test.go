package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"aziz.dev/redirect/internal/resolve"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) ResolveCode(ctx context.Context, code string) (*resolve.Dto, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*resolve.Dto), args.Error(1)
}

func TestRouter_Endpoints(t *testing.T) {
	svc := new(MockService)
	handler := resolve.NewHandler(svc)
	router := NewRouter(handler)

	t.Run("Health Check Endpoint", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/health", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"status":"up"}`, w.Body.String())
	})

	t.Run("Resolve Code Route - Success", func(t *testing.T) {
		svc.On("ResolveCode", mock.Anything, "validcode").Return(&resolve.Dto{
			Code:        "validcode",
			OriginalURL: "https://redirected.com",
		}, nil).Once()

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/validcode", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusFound, w.Code)
		assert.Equal(t, "https://redirected.com", w.Header().Get("Location"))
		svc.AssertExpectations(t)
	})

	t.Run("Method Not Allowed Handled", func(t *testing.T) {
		w := httptest.NewRecorder()
		// Health check is GET only, let's try POST
		req, _ := http.NewRequest(http.MethodPost, "/health", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	})
}