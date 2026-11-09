package resolve

import (
	"context"
	"errors"
	"fmt"

	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

var (
	ErrNotFound     = errors.New("link not found")
	ErrLinkInactive = errors.New("link is not active or expired")
)

type Service interface {
	ResolveCode(ctx context.Context, code string) (*Dto, error)
}

type service struct {
	querier sqlcgen.Querier
}

func NewService(querier sqlcgen.Querier) Service {
	return &service{querier: querier}
}

// ResolveCode counts the click and returns the destination in one atomic
// UPDATE, which also enforces is_active, expiry and max_clicks. If no row is
// updated, a second lookup tells "doesn't exist" apart from "no longer usable".
func (s *service) ResolveCode(ctx context.Context, code string) (*Dto, error) {
	log := logrus.WithField("code", code)

	originalURL, err := s.querier.IncrementClickAndResolve(ctx, code)
	if err == nil {
		return &Dto{Code: code, OriginalURL: originalURL}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		log.WithError(err).Error("Database resolve error")
		return nil, fmt.Errorf("resolve code: %w", err)
	}

	// Failure path only, so the extra query doesn't affect successful redirects.
	if _, err := s.querier.FindByCode(ctx, code); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Warn("Code not found in database")
			return nil, ErrNotFound // map it, so handlers don't depend on pgx
		}
		log.WithError(err).Error("Database lookup error")
		return nil, fmt.Errorf("find by code: %w", err)
	}

	log.Warn("Link is inactive, expired or out of clicks")
	return nil, ErrLinkInactive
}