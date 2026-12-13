package directory

import (
	"context"
	"fmt"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/transport/grpc/directory/converter"
)

type Service interface {
	RequireActive(context.Context, []identity.ID) error
}
type Handler struct {
	pb.UnimplementedIdentityDirectoryServiceServer
	service Service
}

func NewHandler(s Service) (*Handler, error) {
	if s == nil {
		return nil, fmt.Errorf("identity directory service is required")
	}
	return &Handler{service: s}, nil
}
func (h *Handler) RequireActiveIdentities(ctx context.Context, req *pb.RequireActiveIdentitiesRequest) (*pb.RequireActiveIdentitiesResponse, error) {
	ids, err := converter.IdentityIDs(req)
	if err != nil {
		return nil, fmt.Errorf("RequireActiveIdentities input: %w", err)
	}
	if err := h.service.RequireActive(ctx, ids); err != nil {
		return nil, fmt.Errorf("RequireActiveIdentities: %w", err)
	}
	return &pb.RequireActiveIdentitiesResponse{}, nil
}
