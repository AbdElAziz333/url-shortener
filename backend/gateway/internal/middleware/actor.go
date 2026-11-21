package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	GuestCookieName = "guest_id"
	guestCookiePath = "/" // must reach /links and /auth/login (unlike the refresh cookie)
	guestCookieTTL  = 90 * 24 * 3600
	guestDomain     = "localhost" // same as your refresh cookie domain
	actorKey        = "actor"
)

// Actor is the caller: a user (UserID set), a guest (GuestID set),
// or a first-time visitor with no identity yet (both uuid.Nil).
type Actor struct {
	UserID  uuid.UUID
	GuestID uuid.UUID
}

func (a Actor) IsUser() bool   { return a.UserID != uuid.Nil }
func (a Actor) HasOwner() bool { return a.UserID != uuid.Nil || a.GuestID != uuid.Nil }

// ResolveActor:
//   - valid Bearer token                  -> user
//   - Authorization header but invalid    -> 401, so the client refreshes instead of
//                                            silently acting as a guest while logged in
//   - no Authorization header             -> guest from cookie (may be empty)
//
// It never creates the cookie; use EnsureGuest on write endpoints.
func ResolveActor(parser AccessTokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		if h := c.GetHeader("Authorization"); h != "" {
			scheme, token, ok := strings.Cut(h, " ")
			token = strings.TrimSpace(token)
			if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
			userID, err := parser.ParseAccessToken(token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
			c.Set(actorKey, Actor{UserID: userID})
			c.Next()
			return
		}

		guestID, _ := GuestIDFromCookie(c) // uuid.Nil if absent/invalid
		c.Set(actorKey, Actor{GuestID: guestID})
		c.Next()
	}
}

func GetActor(c *gin.Context) (Actor, bool) {
	v, ok := c.Get(actorKey)
	if !ok {
		return Actor{}, false
	}
	a, ok := v.(Actor)
	return a, ok
}

// EnsureGuest gives a first-time visitor a guest identity and sets the cookie.
// Call it only where a guest is actually creating something.
func EnsureGuest(c *gin.Context) Actor {
	a, _ := GetActor(c)
	if a.HasOwner() {
		return a
	}
	a = Actor{GuestID: uuid.New()}
	setGuestCookie(c, a.GuestID.String(), guestCookieTTL)
	c.Set(actorKey, a)
	return a
}

func GuestIDFromCookie(c *gin.Context) (uuid.UUID, bool) {
	raw, err := c.Cookie(GuestCookieName)
	if err != nil {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}

func ClearGuestCookie(c *gin.Context) { setGuestCookie(c, "", -1) }

func setGuestCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(GuestCookieName, value, maxAge, guestCookiePath, guestDomain, false, true) // TODO: Secure=true behind HTTPS
}