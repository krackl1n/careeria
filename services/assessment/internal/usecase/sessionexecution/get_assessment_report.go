package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) GetAssessmentReport(
	ctx context.Context,
	actorID, sessionID uuid.UUID,
	limit int,
	cursor *readmodel.TimeCursor,
) (readmodel.Report, error) {
	if actorID == uuid.Nil {
		return readmodel.Report{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return readmodel.Report{}, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ViewReport); err != nil {
		return readmodel.Report{}, apperr.Access("authorize session", err)
	}

	current, err := s.sessions.GetByID(ctx, sessionID)
	if err != nil {
		return readmodel.Report{}, apperr.Dependency("read report session", err)
	}

	source, err := s.revisions.GetByID(ctx, current.RevisionID)
	if err != nil {
		return readmodel.Report{}, apperr.Dependency("read report revision", err)
	}

	page, err := s.submissions.List(ctx, sessionID, limit, cursor)
	if err != nil {
		return readmodel.Report{}, apperr.Dependency("read report submissions", err)
	}

	reviews, err := s.reviews.List(ctx, sessionID)
	if err != nil {
		return readmodel.Report{}, apperr.Dependency("read report reviews", err)
	}

	overview, err := s.view.GetOverview(ctx, sessionID)
	if err != nil {
		return readmodel.Report{}, apperr.Dependency("read report overview", err)
	}

	result := readmodel.Report{
		Session:       current,
		ScoringPolicy: source.Configuration.ScoringPolicy,
		Tasks:         readmodel.VisibleTasks(source.Tasks),
		Reviews:       reviews,
		Overview:      overview,
		Next:          page.Next,
	}

	for _, attempt := range page.Submissions {
		result.Submissions = append(result.Submissions, readmodel.SubmissionView(attempt))
	}

	return result, nil
}
