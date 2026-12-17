package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) GetSessionDetails(
	ctx context.Context,
	actorID, sessionID uuid.UUID,
) (readmodel.SessionDetails, error) {
	if actorID == uuid.Nil {
		return readmodel.SessionDetails{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ViewSession); err != nil {
		return readmodel.SessionDetails{}, apperr.Access("authorize session", err)
	}

	current, err := s.sessions.GetByID(ctx, sessionID)
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Dependency("read session", err)
	}

	source, err := s.revisions.GetByID(ctx, current.RevisionID)
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Dependency("read session revision", err)
	}

	overview, err := s.view.GetOverview(ctx, sessionID)
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Dependency("read session overview", err)
	}

	result := readmodel.SessionDetails{Session: current, Overview: overview}
	if current.TasksVisible() {
		result.Tasks = readmodel.VisibleTasks(source.Tasks)
	}

	return result, nil
}
