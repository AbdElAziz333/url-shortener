package link

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"time"

	sqlcgen "aziz.dev/shortener/internal/postgres/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound         = errors.New("link not found")
	ErrCodeTaken        = errors.New("code already in use")
	ErrInvalidCode      = errors.New("code must be 4-50 characters: lowercase letters, digits, _ or -")
	ErrInvalidExpiry    = errors.New("expires_at must be in the future")
	ErrInvalidURL       = errors.New("original_url must be a valid http or https URL")
	ErrInvalidMaxClicks = errors.New("max_clicks must be greater than zero")
	ErrCodeGen          = errors.New("could not generate a unique code")
)

const (
	codeLength      = 8
	maxCodeAttempts = 5
	charset         = "abcdefghijklmnopqrstuvwxyz0123456789_-"

	pgUniqueViolation = "23505"
)

// Mirrors the CHECK constraint on link.code.
var codePattern = regexp.MustCompile(`^[a-z0-9_-]{4,50}$`)

type Link struct {
	Code           string
	OriginalURL    string
	ExpiresAt      *time.Time
	Description    string
	MaxClicks      *int32
	ClickCount     int32
	LastAccessedAt *time.Time
	IsActive       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Service interface {
	GetAll(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]Link, error)
	Get(ctx context.Context, userID uuid.UUID, code string) (*Link, error)
	Create(ctx context.Context, userID uuid.UUID, code, originalURL string, expiresAt *time.Time, description string, maxClicks *int32) (*Link, error)
	UpdateLink(ctx context.Context, userID uuid.UUID, code, description string, maxClicks *int32, expiresAt *time.Time) (*Link, error)
	Delete(ctx context.Context, userID uuid.UUID, code string) error
}

type service struct {
	q sqlcgen.Querier
}

func NewService(q sqlcgen.Querier) Service {
	return &service{q: q}
}

func (s *service) GetAll(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]Link, error) {
	rows, err := s.q.ListLinksByUser(ctx, sqlcgen.ListLinksByUserParams{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}

	links := make([]Link, 0, len(rows)) // never nil
	for _, r := range rows {
		links = append(links, toLink(r))
	}
	return links, nil
}

func (s *service) Get(ctx context.Context, userID uuid.UUID, code string) (*Link, error) {
	row, err := s.q.GetLinkByCode(ctx, sqlcgen.GetLinkByCodeParams{Code: code, UserID: userID})
	if err != nil {
		return nil, wrapErr("get link", err)
	}
	return ptr(toLink(row)), nil
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, code, originalURL string, expiresAt *time.Time, description string, maxClicks *int32) (*Link, error) {
	if err := validateURL(originalURL); err != nil {
		return nil, err
	}
	if err := validateMaxClicks(maxClicks); err != nil {
		return nil, err
	}
	expiry, err := normalizeExpiry(expiresAt)
	if err != nil {
		return nil, err
	}

	params := sqlcgen.CreateLinkParams{
		UserID:      userID,
		OriginalUrl: originalURL,
		ExpiresAt:   expiry,
		Description: nilIfEmpty(description),
		MaxClicks:   maxClicks,
	}

	// A custom code gets exactly one attempt; a generated one is retried on collision.
	custom := code != ""
	attempts := maxCodeAttempts
	if custom {
		if !codePattern.MatchString(code) {
			return nil, ErrInvalidCode
		}
		attempts = 1
	}

	for range attempts {
		if !custom {
			code, err = generateRandomCode(codeLength)
			if err != nil {
				return nil, fmt.Errorf("generate code: %w", err)
			}
		}
		params.Code = code

		row, err := s.q.CreateLink(ctx, params)
		if err == nil {
			return ptr(toLink(row)), nil
		}
		if !isUniqueViolation(err) {
			return nil, fmt.Errorf("create link: %w", err)
		}
		if custom {
			return nil, ErrCodeTaken
		}
		// generated code collided: retry with a new one
	}
	return nil, ErrCodeGen
}

// UpdateLink replaces the editable fields: an empty description, nil maxClicks
// or nil expiresAt clears that field (no description / unlimited / never expires).
func (s *service) UpdateLink(ctx context.Context, userID uuid.UUID, code, description string, maxClicks *int32, expiresAt *time.Time) (*Link, error) {
	if err := validateMaxClicks(maxClicks); err != nil {
		return nil, err
	}
	expiry, err := normalizeExpiry(expiresAt)
	if err != nil {
		return nil, err
	}

	row, err := s.q.UpdateLink(ctx, sqlcgen.UpdateLinkParams{
		Code:        code,
		UserID:      userID,
		Description: nilIfEmpty(description),
		MaxClicks:   maxClicks,
		ExpiresAt:   expiry,
	})
	if err != nil {
		return nil, wrapErr("update link", err)
	}
	return ptr(toLink(row)), nil
}

func (s *service) Delete(ctx context.Context, userID uuid.UUID, code string) error {
	n, err := s.q.DeactivateLink(ctx, sqlcgen.DeactivateLinkParams{Code: code, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete link: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// validateURL only accepts absolute http(s) URLs, so the redirect endpoint
// can never be pointed at schemes like javascript: or file:.
func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ErrInvalidURL
	}
	return nil
}

func validateMaxClicks(maxClicks *int32) error {
	if maxClicks != nil && *maxClicks <= 0 {
		return ErrInvalidMaxClicks
	}
	return nil
}

// normalizeExpiry truncates t to midnight UTC and requires it to be strictly
// in the future (tomorrow or later). A nil input means "no expiry" and is
// returned as nil. Use expiry.Before(today) instead if "today" should be allowed.
func normalizeExpiry(t *time.Time) (*time.Time, error) {
	if t == nil {
		return nil, nil
	}

	expiry := truncateToDayUTC(*t)
	if !expiry.After(truncateToDayUTC(time.Now())) {
		return nil, ErrInvalidExpiry
	}
	return &expiry, nil
}

func truncateToDayUTC(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// wrapErr maps "no rows" to ErrNotFound and wraps anything else with context.
func wrapErr(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}

func generateRandomCode(length int) (string, error) {
	upper := big.NewInt(int64(len(charset)))
	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, upper)
		if err != nil {
			return "", err
		}
		b[i] = charset[n.Int64()]
	}
	return string(b), nil
}

// nilIfEmpty stores an empty description as NULL.
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ptr[T any](v T) *T {
	return &v
}

func toLink(l sqlcgen.Link) Link {
	return Link{
		Code:           l.Code,
		OriginalURL:    l.OriginalUrl,
		ExpiresAt:      l.ExpiresAt,
		Description:    deref(l.Description),
		MaxClicks:      l.MaxClicks,
		ClickCount:     l.ClickCount,
		LastAccessedAt: l.LastAccessedAt,
		IsActive:       l.IsActive,
		CreatedAt:      l.CreatedAt,
		UpdatedAt:      l.UpdatedAt,
	}
}