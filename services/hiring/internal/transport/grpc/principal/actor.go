package principal

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/ctxmeta"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Actor(ctx context.Context) (uuid.UUID, error) {
	principal, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok {
		return uuid.Nil, status.Error(codes.Unauthenticated, "authenticated principal is required")
	}
	id, err := uuid.Parse(principal.SubjectID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Error(codes.Unauthenticated, "invalid principal identity")
	}
	return id, nil
}
