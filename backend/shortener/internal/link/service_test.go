package link

import (
	"context"
	"testing"
	"time"

	sqlcgen "aziz.dev/shortener/internal/postgres/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

type mockQuerier struct {
	sqlcgen.Querier
	listFn             func(ctx context.Context, arg sqlcgen.ListLinksByUserParams) ([]sqlcgen.Link, error)
	getByCodeFn        func(ctx context.Context, arg sqlcgen.GetLinkByCodeParams) (sqlcgen.Link, error)
	createLinkFn       func(ctx context.Context, arg sqlcgen.CreateLinkParams) (sqlcgen.Link, error)
	updateExpiryFn     func(ctx context.Context, arg sqlcgen.UpdateLinkExpiryParams) (sqlcgen.Link, error)
	deactivateLinkFn   func(ctx context.Context, arg sqlcgen.DeactivateLinkParams) (int64, error)
}

func (m *mockQuerier) ListLinksByUser(ctx context.Context, arg sqlcgen.ListLinksByUserParams) ([]sqlcgen.Link, error) {
	if m.listFn != nil {
		return m.listFn(ctx, arg)
	}
	return nil, nil
}

func (m *mockQuerier) GetLinkByCode(ctx context.Context, arg sqlcgen.GetLinkByCodeParams) (sqlcgen.Link, error) {
	if m.getByCodeFn != nil {
		return m.getByCodeFn(ctx, arg)
	}
	return sqlcgen.Link{}, pgx.ErrNoRows
}

func (m *mockQuerier) CreateLink(ctx context.Context, arg sqlcgen.CreateLinkParams) (sqlcgen.Link, error) {
	if m.createLinkFn != nil {
		return m.createLinkFn(ctx, arg)
	}
	return sqlcgen.Link{}, nil
}

func (m *mockQuerier) UpdateLinkExpiry(ctx context.Context, arg sqlcgen.UpdateLinkExpiryParams) (sqlcgen.Link, error) {
	if m.updateExpiryFn != nil {
		return m.updateExpiryFn(ctx, arg)
	}
	return sqlcgen.Link{}, nil
}

func (m *mockQuerier) DeactivateLink(ctx context.Context, arg sqlcgen.DeactivateLinkParams) (int64, error) {
	if m.deactivateLinkFn != nil {
		return m.deactivateLinkFn(ctx, arg)
	}
	return 0, nil
}

func TestService_Get_NotFound(t *testing.T) {
	mq := &mockQuerier{
		getByCodeFn: func(ctx context.Context, arg sqlcgen.GetLinkByCodeParams) (sqlcgen.Link, error) {
			return sqlcgen.Link{}, pgx.ErrNoRows
		},
	}
	s := NewService(mq)

	userID := uuid.New()
	link, err := s.Get(context.Background(), userID, "notfound")

	assert.Nil(t, link)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestService_Create_InvalidExpiry(t *testing.T) {
	mq := &mockQuerier{}
	s := NewService(mq)

	userID := uuid.New()
	pastExpiry := time.Now().AddDate(0, 0, -1)
	link, err := s.Create(context.Background(), userID, "http://example.com", &pastExpiry)

	assert.Nil(t, link)
	assert.ErrorIs(t, err, ErrInvalidExpiry)
}

func TestService_Delete_Success(t *testing.T) {
	mq := &mockQuerier{
		deactivateLinkFn: func(ctx context.Context, arg sqlcgen.DeactivateLinkParams) (int64, error) {
			return 1, nil
		},
	}
	s := NewService(mq)

	userID := uuid.New()
	err := s.Delete(context.Background(), userID, "validcode")
	assert.NoError(t, err)
}

func TestService_Delete_NotFound(t *testing.T) {
	mq := &mockQuerier{
		deactivateLinkFn: func(ctx context.Context, arg sqlcgen.DeactivateLinkParams) (int64, error) {
			return 0, nil
		},
	}
	s := NewService(mq)

	userID := uuid.New()
	err := s.Delete(context.Background(), userID, "missingcode")
	assert.ErrorIs(t, err, ErrNotFound)
}