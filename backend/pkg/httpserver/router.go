package httpserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(healthPath string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())

	r.GET(healthPath, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "up"})
	})

	return r
}