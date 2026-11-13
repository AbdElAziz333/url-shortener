package server

import (
	"aziz.dev/pkg/httpserver"
	"aziz.dev/redirect/internal/resolve"
	"github.com/gin-gonic/gin"
)

func NewRouter(resolverHandler *resolve.Handler) *gin.Engine {
	router := httpserver.NewRouter("/health")
	router.HandleMethodNotAllowed = true
	router.GET("/:code", resolverHandler.ResolveCode)
	return router
}