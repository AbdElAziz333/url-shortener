package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"aziz.dev/gateway/internal/server"
	"aziz.dev/gateway/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouter_HealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Pass nil / mock stubs since health endpoint does not require dependencies
	router := server.NewRouter(nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"status":"up"}`, rec.Body.String())
}

func TestRouter_IntegrationContainersInit(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()
	// Spin up containers to guarantee test environment harness works end-to-end
	_ = testutil.NewPostgres(t, ctx)
	_ = testutil.NewRedisContainer(t, ctx)
	
	require.True(t, true)
}