package identity

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	RequireActiveIdentities(context.Context, *pb.RequireActiveIdentitiesRequest, ...grpc.CallOption) (*pb.RequireActiveIdentitiesResponse, error)
}

type Directory struct {
	client Client
}

func NewDirectory(client Client) (*Directory, error) {
	if client == nil {
		return nil, fmt.Errorf("identity directory gRPC client is required")
	}
	return &Directory{client: client}, nil
}

func (d *Directory) RequireIdentity(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("require invitation recipient: %w", domain.ErrInvalid)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("require invitation recipient: %w", err)
	}
	result, err := d.client.RequireActiveIdentities(ctx, &pb.RequireActiveIdentitiesRequest{IdentityIds: []string{id.String()}})
	if err == nil {
		if result == nil {
			return fmt.Errorf("identity directory returned no response")
		}
		return nil
	}
	var cause error
	switch status.Code(err) {
	case codes.NotFound:
		cause = domain.ErrNotFound
	case codes.InvalidArgument:
		cause = domain.ErrInvalid
	case codes.FailedPrecondition:
		cause = domain.ErrState
	case codes.Canceled:
		cause = context.Canceled
	case codes.DeadlineExceeded:
		cause = context.DeadlineExceeded
	default:
		slog.ErrorContext(ctx, "Identity directory RPC failed", "error", err)
		return fmt.Errorf("identity directory RPC failed (%s)", status.Code(err))
	}
	return fmt.Errorf("require invitation recipient: %w", cause)
}

func (d *Directory) DisplayNames(ctx context.Context, ids []string) (map[string]string, error) {
	result, err := d.client.RequireActiveIdentities(ctx, &pb.RequireActiveIdentitiesRequest{IdentityIds: ids, IncludeDisplayNames: true})
	if err != nil {
		return nil, fmt.Errorf("company member display names: %w", err)
	}
	return result.GetDisplayNames(), nil
}
