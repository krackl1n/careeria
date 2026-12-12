package recipient

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
)

type Service interface {
	GetEmail(context.Context, identity.ID) (identity.EmailAddress, error)
}

type Handler struct {
	pb.UnimplementedIdentityRecipientServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("recipient service is required")
	}
	return &Handler{service: service}, nil
}
