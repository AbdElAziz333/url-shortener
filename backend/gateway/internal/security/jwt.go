package security

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aziz.dev/gateway/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	issuer = "gateway"
	minSecretLen = 32 // HS256
)

type tokenType string

const (
	typeAccess  tokenType = "access"
	typeRefresh tokenType = "refresh"
)

var ErrInvalidToken = errors.New("invalid token")

type Service interface {
	// NewTokenPair signs an access and a refresh token and registers the refresh token in the store.
	NewTokenPair(ctx context.Context, userID uuid.UUID) (*TokenPair, error)
	ParseAccessToken(token string) (uuid.UUID, error)
	// ConsumeRefreshToken validates the token and invalidates it, so it cannot be reused.
	ConsumeRefreshToken(ctx context.Context, token string) (uuid.UUID, error)
	RevokeRefreshToken(ctx context.Context, token string) error
}

type Claims struct {
	Type tokenType `json:"token_type"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	RefreshTTL   time.Duration // lets the handler set the cookie max-age without duplicating config
}

type service struct {
	config *config.JWT
	store  RefreshStore
	secret []byte
}

func NewService(cfg *config.JWT, store RefreshStore) (Service, error) {
	if len(cfg.Secret) < minSecretLen {
		return nil, fmt.Errorf("jwt secret must be at least %d bytes", minSecretLen)
	}
	if cfg.RefreshExpiry <= cfg.AccessExpiry {
		return nil, errors.New("refresh expiry must be greater than access expiry")
	}
	return &service{
		config: cfg,
		store:  store,
		secret: []byte(cfg.Secret),
	}, nil
}

func (s *service) NewTokenPair(ctx context.Context, userID uuid.UUID) (*TokenPair, error) {
	access, _, err := s.sign(userID, typeAccess, s.config.AccessExpiry)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	refresh, jti, err := s.sign(userID, typeRefresh, s.config.RefreshExpiry)
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	if err := s.store.Save(ctx, jti, userID, s.config.RefreshExpiry); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		RefreshTTL:   s.config.RefreshExpiry,
	}, nil
}

func (s *service) ParseAccessToken(token string) (uuid.UUID, error) {
	_, userID, err := s.parse(token, typeAccess)
	return userID, err
}

func (s *service) ConsumeRefreshToken(ctx context.Context, token string) (uuid.UUID, error) {
	claims, userID, err := s.parse(token, typeRefresh)
	if err != nil {
		return uuid.Nil, err
	}

	owner, err := s.store.Consume(ctx, claims.ID)
	if err != nil {
		return uuid.Nil, err
	}
	if owner != userID {
		return uuid.Nil, ErrInvalidToken
	}
	return userID, nil
}

func (s *service) RevokeRefreshToken(ctx context.Context, token string) error {
	claims, _, err := s.parse(token, typeRefresh)
	if err != nil {
		return err
	}
	return s.store.Delete(ctx, claims.ID)
}

// sign returns the signed token and its jti.
func (s *service) sign(userID uuid.UUID, typ tokenType, ttl time.Duration) (string, string, error) {
	now := time.Now()
	jti := uuid.NewString()

	claims := Claims{
		Type: typ,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID.String(),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	return token, jti, err
}

// parse verifies signature, issuer, expiry and token type.
func (s *service) parse(token string, want tokenType) (*Claims, uuid.UUID, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil || claims.Type != want || claims.ID == "" {
		return nil, uuid.Nil, ErrInvalidToken
	}
	return claims, userID, nil
}