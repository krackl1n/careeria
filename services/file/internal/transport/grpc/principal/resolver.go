package principal

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
)

type Resolver struct {
	services map[uuid.UUID]string
}

func NewResolver(identities map[string]uuid.UUID) (*Resolver, error) {
	if len(identities) == 0 {
		return nil, fmt.Errorf("file service identities are required")
	}
	services := make(map[uuid.UUID]string, len(identities))
	for name, id := range identities {
		if name == "" || strings.ContainsAny(name, " \t\r\n") || id == uuid.Nil {
			return nil, fmt.Errorf("file service identity requires a canonical name and nonzero UUID")
		}
		if _, ok := services[id]; ok {
			return nil, fmt.Errorf("file service identity cannot belong to multiple services")
		}
		services[id] = name
	}
	return &Resolver{services: services}, nil
}

func (r *Resolver) Caller(ctx context.Context) (access.Caller, error) {
	p, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok {
		return access.Caller{}, status.Error(codes.Unauthenticated, "trusted service principal is required")
	}
	id, err := uuid.Parse(p.SubjectID)
	if err != nil || id == uuid.Nil {
		return access.Caller{}, status.Error(codes.Unauthenticated, "invalid service principal identity")
	}
	if r == nil {
		return access.Caller{}, status.Error(codes.Internal, "service principal resolver is unavailable")
	}
	service, ok := r.services[id]
	if !ok {
		return access.Caller{}, status.Error(codes.PermissionDenied, "service identity is not allowed to call File Service")
	}
	return access.Caller{IdentityID: id, Service: service}, nil
}
