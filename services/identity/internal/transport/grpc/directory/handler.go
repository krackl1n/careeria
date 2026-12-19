package directory

import (
	"context"
	"fmt"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identityprofile"
	"github.com/krackl1n/careeria/services/identity/internal/transport/grpc/directory/converter"
)

type Service interface {
	RequireActive(context.Context, []identity.ID) error
}
type Profiles interface {
	Get(context.Context, identity.ID) (*identityprofile.Profile, error)
}
type Handler struct {
	pb.UnimplementedIdentityDirectoryServiceServer
	service  Service
	profiles Profiles
}

func NewHandler(s Service, profiles Profiles) (*Handler, error) {
	if s == nil || profiles == nil {
		return nil, fmt.Errorf("identity directory service is required")
	}
	return &Handler{service: s, profiles: profiles}, nil
}
func (h *Handler) RequireActiveIdentities(ctx context.Context, req *pb.RequireActiveIdentitiesRequest) (*pb.RequireActiveIdentitiesResponse, error) {
	ids, err := converter.IdentityIDs(req)
	if err != nil {
		return nil, fmt.Errorf("RequireActiveIdentities input: %w", err)
	}
	if err := h.service.RequireActive(ctx, ids); err != nil {
		return nil, fmt.Errorf("RequireActiveIdentities: %w", err)
	}
	result := &pb.RequireActiveIdentitiesResponse{}
	if req.IncludeDisplayNames {
		result.DisplayNames = make(map[string]string, len(ids))
		for _, id := range ids {
			profile, err := h.profiles.Get(ctx, id)
			if err == nil {
				result.DisplayNames[id.UUID().String()] = profile.GivenName + " " + profile.FamilyName
			}
		}
	}
	return result, nil
}
