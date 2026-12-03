package candidatequery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (s *Service) check(ctx context.Context, actor, candidate, version uuid.UUID, permission Permission) (bool, error) {
	if actor == uuid.Nil {
		return false, domain.ErrUnauthenticated
	}

	allowed, err := s.deps.Authorizer.Check(ctx, Request{
		ActorID:         actor,
		CandidateID:     candidate,
		ResumeVersionID: version,
		Permission:      permission,
	})
	if err != nil {
		return false, errors.Join(domain.ErrDependency, err)
	}

	return allowed, nil
}
