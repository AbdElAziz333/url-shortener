package resolve

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ResolveCode(c *gin.Context) {
	code := c.Param("code")
	log := logrus.WithField("code", code)
	log.Info("Received resolve request")

	if code == "" {
		log.Warn("Missing code parameter")
		c.JSON(http.StatusBadRequest, gin.H{"error": "code is required"})
		return
	}

	redirect, err := h.service.ResolveCode(c.Request.Context(), code)
	switch {
	case err == nil:
		// 302, not 301: browsers must not cache the redirect, or expiry,
		// click limits and deletion would stop applying.
		log.WithField("original_url", redirect.OriginalURL).Info("Successfully resolved code, redirecting")
		c.Redirect(http.StatusFound, redirect.OriginalURL)
	case errors.Is(err, ErrNotFound):
		log.Warn("Link not found")
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrLinkInactive):
		log.Warn("Link is inactive, expired or out of clicks")
		c.JSON(http.StatusGone, gin.H{"error": err.Error()})
	default:
		log.WithError(err).Error("Failed to resolve code")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}