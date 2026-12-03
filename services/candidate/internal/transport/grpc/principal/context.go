package principal

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/ctxmeta"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func Actor(ctx context.Context) (uuid.UUID, error) {
	p, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok {
		return uuid.Nil, domain.ErrUnauthenticated
	}

	id, err := uuid.Parse(p.SubjectID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ErrUnauthenticated
	}

	return id, nil
}
