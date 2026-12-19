package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) GetMyAssignedAssessments(
	ctx context.Context,
	actorID uuid.UUID,
	statuses []session.Status,
	limit int,
	cursor *readmodel.TimeCursor,
) (readmodel.AssignedPage, error) {
	if actorID == uuid.Nil {
		return readmodel.AssignedPage{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	candidateID, err := s.candidates.OwnedCandidateID(ctx, actorID)
	if err != nil {
		return readmodel.AssignedPage{}, apperr.Access("resolve candidate identity", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, access.Scope{CandidateID: candidateID, VerifiedOwnerID: actorID}, access.ViewSession); err != nil {
		return readmodel.AssignedPage{}, apperr.Access("authorize assignment listing", err)
	}

	result, err := s.view.ListAssigned(ctx, candidateID, statuses, limit, cursor)
	return result, apperr.Dependency("list assigned assessments", err)
}
