package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) StartSession(
	ctx context.Context,
	actorID, sessionID uuid.UUID,
	expected int64,
) (readmodel.SessionDetails, error) {
	if actorID == uuid.Nil {
		return readmodel.SessionDetails{}, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ExecuteSession); err != nil {
		return readmodel.SessionDetails{}, apperr.Access("authorize session", err)
	}

	candidateID, err := s.candidates.OwnedCandidateID(ctx, actorID)
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Access("resolve candidate identity", err)
	}

	var result readmodel.SessionDetails
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.sessions.Lock(tx, sessionID)
		if err != nil {
			return apperr.Dependency("lock session", err)
		}

		if err := current.RequireCandidate(candidateID); err != nil {
			return apperr.Access("session candidate", err)
		}

		if err := current.ExpectVersion(expected); err != nil {
			return apperr.Domain("session version", err)
		}

		source, err := s.revisions.GetByID(tx, current.RevisionID)
		if err != nil {
			return apperr.Dependency("read session revision", err)
		}

		now := s.clock.Now().UTC()
		if err := current.Start(source, now); err != nil {
			return apperr.Domain("start session", err)
		}

		if err := s.sessions.Update(tx, current, expected); err != nil {
			return apperr.Dependency("save session start", err)
		}

		payload, err := s.encoder.Encode(event.AssessmentStarted{
			SessionID: current.ID,
			Version:   current.Version,
			StartedAt: current.StartedAt,
			ExpiresAt: current.ExpiresAt,
		})
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentStarted", err)
		}

		if err := s.outbox.Create(
			tx, s.ids.New(), s.ids.New(), current.ID,
			"AssessmentSession", "AssessmentStarted",
			current.Version, payload, now,
		); err != nil {
			return apperr.Dependency("save AssessmentStarted event", err)
		}

		overview, err := s.view.GetOverview(tx, current.ID)
		if err != nil {
			return apperr.Dependency("read session overview", err)
		}

		result = readmodel.SessionDetails{
			Session:  current,
			Tasks:    readmodel.VisibleTasks(source.Tasks),
			Overview: overview,
		}

		return nil
	})
	if err != nil {
		return readmodel.SessionDetails{}, apperr.Dependency("start session transaction", err)
	}

	return result, nil
}
