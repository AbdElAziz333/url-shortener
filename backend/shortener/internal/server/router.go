package server

import (
	"aziz.dev/pkg/httpserver"
	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	return httpserver.NewRouter("/shortener/health")
}