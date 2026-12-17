package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) PollSubmissionResult(
	ctx context.Context,
	actorID, sessionID, submissionID uuid.UUID,
) (readmodel.SubmissionResult, error) {
	if actorID == uuid.Nil {
		return readmodel.SubmissionResult{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return readmodel.SubmissionResult{}, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ViewSession); err != nil {
		return readmodel.SubmissionResult{}, apperr.Access("authorize session", err)
	}

	entity, err := s.submissions.GetByID(ctx, sessionID, submissionID)
	if err != nil {
		return readmodel.SubmissionResult{}, apperr.Dependency("read submission result", err)
	}

	return readmodel.SubmissionView(entity), nil
}
