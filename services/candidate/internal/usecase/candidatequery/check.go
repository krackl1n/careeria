package candidatequery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
)

func (s *Service) check(ctx context.Context, actor, candidate, version uuid.UUID, permission access.Permission) (bool, error) {
	if actor == uuid.Nil {
		return false, domain.ErrUnauthenticated
	}
	allowed, err := s.deps.Authorizer.Check(ctx, access.Request{ActorID: actor, CandidateID: candidate, ResumeVersionID: version, Permission: permission})
	if err != nil {
		return false, errors.Join(domain.ErrDependency, err)
	}
	return allowed, nil
}
