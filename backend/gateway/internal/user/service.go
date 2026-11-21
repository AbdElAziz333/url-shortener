package user

import (
	"context"
	"errors"
	"fmt"

	sqlcgen "aziz.dev/gateway/internal/postgres/sqlc"
	"aziz.dev/gateway/internal/security"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

const pgUniqueViolation = "23505"

var (
	ErrEmailTaken         = errors.New("email already in use")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveAccount    = errors.New("account is not active")
)

type Service interface {
	Signup(ctx context.Context, r *SignupRequest) error
	// Login returns the token pair and the authenticated user's ID.
	Login(ctx context.Context, r *LoginRequest) (*security.TokenPair, uuid.UUID, error)
	Refresh(ctx context.Context, refreshToken string) (*security.TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	Me(ctx context.Context, id uuid.UUID) (*sqlcgen.FindByIDRow, error)
}

type service struct {
	querier    sqlcgen.Querier
	jwtService security.Service
}

func NewService(querier sqlcgen.Querier, jwtService security.Service) Service {
	return &service{
		querier:    querier,
		jwtService: jwtService,
	}
}

func (s *service) Signup(ctx context.Context, r *SignupRequest) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(r.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	err = s.querier.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        r.Email,
		PasswordHash: string(hash),
		IsActive:     true,
	})

	// The UNIQUE constraint is the source of truth; a pre-check would race.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return ErrEmailTaken
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (s *service) Login(ctx context.Context, r *LoginRequest) (*security.TokenPair, uuid.UUID, error) {
	u, err := s.querier.FindByEmail(ctx, r.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, uuid.Nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("find user by email: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(r.Password)); err != nil {
		logrus.WithField("user_id", u.ID).Warn("invalid password attempt")
		return nil, uuid.Nil, ErrInvalidCredentials
	}

	if !u.IsActive {
		return nil, uuid.Nil, ErrInactiveAccount
	}

	tokens, err := s.jwtService.NewTokenPair(ctx, u.ID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	return tokens, u.ID, nil
}

// Refresh rotates the refresh token: the old one is consumed, a new pair is issued.
func (s *service) Refresh(ctx context.Context, refreshToken string) (*security.TokenPair, error) {
	userID, err := s.jwtService.ConsumeRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	u, err := s.querier.FindByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, security.ErrInvalidToken // user was deleted
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}

	if !u.IsActive {
		return nil, ErrInactiveAccount
	}

	return s.jwtService.NewTokenPair(ctx, userID)
}

// Logout revokes the refresh token. An invalid or expired token is not an
// error: the caller wants to be logged out and already is.
func (s *service) Logout(ctx context.Context, refreshToken string) error {
	err := s.jwtService.RevokeRefreshToken(ctx, refreshToken)
	if errors.Is(err, security.ErrInvalidToken) {
		return nil
	}
	return err
}

func (s *service) Me(ctx context.Context, id uuid.UUID) (*sqlcgen.FindByIDRow, error) {
	u, err := s.querier.FindByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return &u, nil
}