package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) FinalizeSession(
	ctx context.Context,
	actorID, sessionID uuid.UUID,
	expected int64,
) (*session.Session, error) {
	if actorID == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return nil, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ExecuteSession); err != nil {
		return nil, apperr.Access("authorize session", err)
	}

	candidateID, err := s.candidates.OwnedCandidateID(ctx, actorID)
	if err != nil {
		return nil, apperr.Access("resolve candidate identity", err)
	}

	var result *session.Session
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

		now := s.clock.Now().UTC()
		if err := current.Finalize(now); err != nil {
			return apperr.Domain("finalize session", err)
		}

		if err := s.sessions.Update(tx, current, expected); err != nil {
			return apperr.Dependency("save finalized session", err)
		}

		payload, err := s.encoder.Encode(event.AssessmentSubmitted{
			SessionID:   current.ID,
			Version:     current.Version,
			SubmittedAt: current.SubmittedAt,
		})
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentSubmitted", err)
		}

		if err := s.outbox.Create(
			tx, s.ids.New(), s.ids.New(), current.ID,
			"AssessmentSession", "AssessmentSubmitted",
			current.Version, payload, now,
		); err != nil {
			return apperr.Dependency("save AssessmentSubmitted event", err)
		}

		result = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("finalize session transaction", err)
	}

	return result, nil
}
