package link

import (
	"context"
	"testing"
	"time"

	"aziz.dev/shortener/internal/pb"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockService struct {
	Service
	getAllFn       func(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]Link, error)
	getFn          func(ctx context.Context, userID uuid.UUID, code string) (*Link, error)
	createFn       func(ctx context.Context, userID uuid.UUID, code, originalURL string, expiresAt *time.Time, description string, maxClicks *int32) (*Link, error)
	updateLinkFn func(ctx context.Context, userID uuid.UUID, code, description string, maxClicks *int32, expiresAt *time.Time) (*Link, error)
	deleteFn       func(ctx context.Context, userID uuid.UUID, code string) error
}

func (m *mockService) GetAll(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]Link, error) {
	if m.getAllFn != nil {
		return m.getAllFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (m *mockService) Get(ctx context.Context, userID uuid.UUID, code string) (*Link, error) {
	if m.getFn != nil {
		return m.getFn(ctx, userID, code)
	}
	return nil, ErrNotFound
}

func (m *mockService) Create(ctx context.Context, userID uuid.UUID, code, originalURL string, expiresAt *time.Time, description string, maxClicks *int32) (*Link, error) {
	if m.createFn != nil {
		return m.createFn(ctx, userID, code, originalURL, expiresAt, description, maxClicks)
	}
	return &Link{Code: "abc12345", OriginalURL: originalURL, IsActive: true, CreatedAt: time.Now()}, nil
}

func (m *mockService) Delete(ctx context.Context, userID uuid.UUID, code string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, userID, code)
	}
	return nil
}

func TestGRPCServer_GetLink_InvalidUserID(t *testing.T) {
	srv := NewGRPCServer(&mockService{})
	_, err := srv.GetLink(context.Background(), &pb.GetLinkRequest{
		UserId: "not-a-uuid",
		Code:   "abc12345",
	})

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "invalid user id", st.Message())
}

func TestGRPCServer_GetLink_NotFound(t *testing.T) {
	srv := NewGRPCServer(&mockService{
		getFn: func(ctx context.Context, userID uuid.UUID, code string) (*Link, error) {
			return nil, ErrNotFound
		},
	})

	uid := uuid.New()
	_, err := srv.GetLink(context.Background(), &pb.GetLinkRequest{
		UserId: uid.String(),
		Code:   "missing",
	})

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
}

func TestGRPCServer_CreateLink_Success(t *testing.T) {
	uid := uuid.New()
	now := time.Now()
	srv := NewGRPCServer(&mockService{
		createFn: func(ctx context.Context, userID uuid.UUID, code, originalURL string, expiresAt *time.Time, description string, maxClicks *int32) (*Link, error) {
			return &Link{
				Code:        "abc12345",
				OriginalURL: originalURL,
				IsActive:    true,
				CreatedAt:   now,
			}, nil
		},
	})

	resp, err := srv.CreateLink(context.Background(), &pb.CreateLinkRequest{
		UserId:      uid.String(),
		OriginalUrl: "https://example.com",
	})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "abc12345", resp.Link.Code)
	assert.Equal(t, "https://example.com", resp.Link.OriginalUrl)
}