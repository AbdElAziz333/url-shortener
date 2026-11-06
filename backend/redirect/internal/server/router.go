package server

import (
	"net/http"

	"aziz.dev/redirect/internal/resolve"
	"github.com/gin-gonic/gin"
)

func NewRouter(resolverHandler *resolve.Handler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.HandleMethodNotAllowed = true

	router.GET("/health", healthHandler)

	router.GET("/:code", resolverHandler.ResolveCode)

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "up"})
}
