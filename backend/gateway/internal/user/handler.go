package user

import (
	"context"
	"errors"
	"net/http"

	"aziz.dev/gateway/internal/middleware"
	"aziz.dev/gateway/internal/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

const (
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/auth" // only sent to /auth/refresh and /auth/logout
	cookieDomain      = "localhost"
)

// GuestLinkMerger is implemented by grpcclient.Clients.
type GuestLinkMerger interface {
	MergeGuestLinks(ctx context.Context, userID, guestID uuid.UUID) (int32, error)
}

type Handler struct {
	service Service
	merger  GuestLinkMerger
}

func NewHandler(service Service, merger GuestLinkMerger) *Handler {
	return &Handler{service: service, merger: merger}
}

func (h *Handler) Me(c *gin.Context) {
	id, ok := middleware.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	u, err := h.service.Me(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": u})
}

func (h *Handler) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Signup(c.Request.Context(), &req); err != nil {
		respondError(c, err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, userID, err := h.service.Login(c.Request.Context(), &req)
	if err != nil {
		respondError(c, err)
		return
	}

	h.mergeGuestLinks(c, userID)
	writeTokens(c, tokens)
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie(refreshCookieName)
	if err != nil {
		respondError(c, security.ErrInvalidToken)
		return
	}

	tokens, err := h.service.Refresh(c.Request.Context(), refreshToken)
	if err != nil {
		// Drop the dead cookie so the client stops sending it.
		if errors.Is(err, security.ErrInvalidToken) {
			setRefreshCookie(c, "", -1)
		}
		respondError(c, err)
		return
	}

	writeTokens(c, tokens)
}

func (h *Handler) Logout(c *gin.Context) {
	if refreshToken, err := c.Cookie(refreshCookieName); err == nil {
		if err := h.service.Logout(c.Request.Context(), refreshToken); err != nil {
			respondError(c, err)
			return
		}
	}

	setRefreshCookie(c, "", -1)
	c.Status(http.StatusOK)
}

// mergeGuestLinks claims the guest's links for the user who just logged in.
// A failure never blocks login; the cookie stays so the next login retries.
func (h *Handler) mergeGuestLinks(c *gin.Context, userID uuid.UUID) {
	guestID, ok := middleware.GuestIDFromCookie(c)
	if !ok {
		return
	}

	n, err := h.merger.MergeGuestLinks(c.Request.Context(), userID, guestID)
	if err != nil {
		logrus.WithError(err).WithField("user_id", userID).Error("merge guest links failed")
		return
	}

	logrus.WithFields(logrus.Fields{"user_id": userID, "links": n}).Info("merged guest links")
	middleware.ClearGuestCookie(c)
}

func writeTokens(c *gin.Context, tokens *security.TokenPair) {
	c.Header("access_token", tokens.AccessToken)
	setRefreshCookie(c, tokens.RefreshToken, int(tokens.RefreshTTL.Seconds()))
	c.Status(http.StatusOK)
}

// setRefreshCookie is the only place the cookie attributes are defined, so
// setting and clearing always use matching Path/Domain (browsers need that to delete it).
func setRefreshCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, value, maxAge, refreshCookiePath, cookieDomain, false, true) // TODO: Secure=true behind HTTPS
}

// respondError maps service errors to HTTP responses without leaking internals.
func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, security.ErrInvalidToken):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	case errors.Is(err, ErrInactiveAccount):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		logrus.WithError(err).WithField("path", c.Request.URL.Path).Error("request failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}