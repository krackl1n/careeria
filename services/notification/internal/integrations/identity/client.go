package identity

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

var ErrUnavailable = errors.New("identity recipient directory is unavailable")
var ErrInvalidResponse = errors.New("identity recipient directory returned invalid data")

type Client struct {
	client pb.IdentityRecipientServiceClient
}

func NewClient(connection grpc.ClientConnInterface) (*Client, error) {
	if connection == nil {
		return nil, fmt.Errorf("identity gRPC connection is required")
	}
	return &Client{client: pb.NewIdentityRecipientServiceClient(connection)}, nil
}

func (c *Client) GetEmail(ctx context.Context, id uuid.UUID) (recipient.Email, error) {
	if id == uuid.Nil {
		return recipient.Email{}, fmt.Errorf("get recipient email: %w", domain.ErrInvalid)
	}
	response, err := c.client.GetRecipientEmail(ctx, &pb.GetRecipientEmailRequest{IdentityId: id.String()})
	if err != nil {
		mapped := ErrUnavailable
		switch status.Code(err) {
		case codes.NotFound:
			mapped = domain.ErrNotFound
		case codes.FailedPrecondition:
			mapped = domain.ErrEmailUnavailable
		case codes.PermissionDenied, codes.Unauthenticated:
			mapped = ErrUnavailable
		case codes.InvalidArgument:
			mapped = domain.ErrInvalid
		case codes.Canceled:
			mapped = context.Canceled
		case codes.DeadlineExceeded:
			mapped = context.DeadlineExceeded
		}
		return recipient.Email{}, fmt.Errorf("identity recipient email lookup: %w", mapped)
	}
	responseID, err := uuid.Parse(response.GetIdentityId())
	if err != nil || responseID != id {
		return recipient.Email{}, fmt.Errorf("recipient identity mismatch: %w", ErrInvalidResponse)
	}
	email, err := recipient.NewEmail(responseID, response.GetEmail())
	if err != nil {
		return recipient.Email{}, fmt.Errorf("recipient email: %w", ErrInvalidResponse)
	}
	return email, nil
}
