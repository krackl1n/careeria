package principal

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/ctxmeta"
)

func Actor(ctx context.Context) (uuid.UUID, error) {
	p, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok {
		return uuid.Nil, apperr.New(apperr.TypeUnauthorized, "candidate_rpc_actor_required", "authenticated principal is required", nil)
	}

	id, err := uuid.Parse(p.SubjectID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.TypeUnauthorized, "candidate_rpc_actor_required", "authenticated principal is required", nil)
	}

	return id, nil
}
