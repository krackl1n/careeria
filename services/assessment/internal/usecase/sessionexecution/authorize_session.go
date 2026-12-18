package sessionexecution

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
)

// Explicit grants also cover reviewers who do not have a candidate profile.
func (s *Service) authorizeSession(ctx context.Context, actor uuid.UUID, scope access.Scope, action access.Action) error {
	err := s.authorizer.Authorize(ctx, actor, scope, action)
	if !errors.Is(err, domain.ErrForbidden) || scope.CandidateID == uuid.Nil || scope.SessionID == uuid.Nil || (action != access.ViewSession && action != access.ExecuteSession) {
		return err
	}
	candidate, lookupErr := s.candidates.OwnedCandidateID(ctx, actor)
	if lookupErr != nil || candidate != scope.CandidateID {
		return err
	}
	scope.VerifiedOwnerID = actor
	return s.authorizer.Authorize(ctx, actor, scope, action)
}
