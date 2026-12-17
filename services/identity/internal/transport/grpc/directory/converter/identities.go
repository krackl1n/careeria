package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func IdentityIDs(req *pb.RequireActiveIdentitiesRequest) ([]identity.ID, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	result := make([]identity.ID, len(req.IdentityIds))
	for i, raw := range req.IdentityIds {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return nil, status.Error(codes.InvalidArgument, "invalid identity ID")
		}
		result[i] = identity.ID(id)
	}
	return result, nil
}
