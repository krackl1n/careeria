package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) InitializeLiveCoding(
	ctx context.Context,
	actorID, sessionID uuid.UUID,
) (readmodel.LiveCodingAccess, error) {
	if actorID == uuid.Nil {
		return readmodel.LiveCodingAccess{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return readmodel.LiveCodingAccess{}, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.JoinLiveCoding); err != nil {
		return readmodel.LiveCodingAccess{}, apperr.Access("authorize session", err)
	}

	current, err := s.sessions.GetByID(ctx, sessionID)
	if err != nil {
		return readmodel.LiveCodingAccess{}, apperr.Dependency("read live coding session", err)
	}

	if !current.IsReviewer(actorID) {
		candidateID, err := s.candidates.OwnedCandidateID(ctx, actorID)
		if err != nil {
			return readmodel.LiveCodingAccess{}, apperr.Access("resolve live coding candidate", err)
		}

		if err := current.RequireCandidate(candidateID); err != nil {
			return readmodel.LiveCodingAccess{}, apperr.Access("live coding participant", err)
		}
	}

	source, err := s.revisions.GetByID(ctx, current.RevisionID)
	if err != nil {
		return readmodel.LiveCodingAccess{}, apperr.Dependency("read live coding revision", err)
	}

	now := s.clock.Now().UTC()
	if err := current.RequireLiveCoding(source, now); err != nil {
		return readmodel.LiveCodingAccess{}, apperr.Domain("live coding availability", err)
	}

	expires, err := current.LiveCodingExpiry(s.liveTokenTTL, now)
	if err != nil {
		return readmodel.LiveCodingAccess{}, apperr.Domain("live coding token lifetime", err)
	}

	result, err := s.liveCoding.IssueAccess(ctx, sessionID, actorID, expires)
	return result, apperr.Dependency("issue live coding access", err)
}
