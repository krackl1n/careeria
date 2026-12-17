package principal

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/krackl1n/careeria/ctxmeta"
)

func Actor(ctx context.Context) (uuid.UUID, error) {
	principal, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok {
		return uuid.Nil, status.Error(codes.Unauthenticated, "trusted principal is required")
	}

	actor, err := uuid.Parse(principal.SubjectID)
	if err != nil || actor == uuid.Nil {
		return uuid.Nil, status.Error(codes.Unauthenticated, "invalid principal identity")
	}

	return actor, nil
}
