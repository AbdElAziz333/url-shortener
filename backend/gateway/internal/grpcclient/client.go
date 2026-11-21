package grpcclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	linkpb "aziz.dev/pkg/gen/link"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clients struct {
	Link  linkpb.LinkServiceClient
	conns []*grpc.ClientConn
}

func NewClients(shortenerAddr string) (*Clients, error) {
	shortenerConn, err := dial(shortenerAddr)
	if err != nil {
		return nil, fmt.Errorf("dial shortener: %w", err)
	}

	return &Clients{
		Link:  linkpb.NewLinkServiceClient(shortenerConn),
		conns: []*grpc.ClientConn{shortenerConn},
	}, nil
}

func (c *Clients) Close() error {
	var errs []error
	for _, conn := range c.conns {
		errs = append(errs, conn.Close())
	}
	return errors.Join(errs...)
}

// MergeGuestLinks moves a guest's links to a user and returns how many moved.
func (c *Clients) MergeGuestLinks(ctx context.Context, userID, guestID uuid.UUID) (int32, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second) // never let this hang a login
	defer cancel()

	resp, err := c.Link.MergeGuestLinks(ctx, &linkpb.MergeGuestLinksRequest{
		UserId:  userID.String(),
		GuestId: guestID.String(),
	})
	if err != nil {
		return 0, err
	}
	return resp.GetMerged(), nil
}

func dial(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
}