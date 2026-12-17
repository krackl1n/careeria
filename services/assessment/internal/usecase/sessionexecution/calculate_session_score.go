package sessionexecution

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) CalculateSessionScore(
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

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.EvaluateSession); err != nil {
		return nil, apperr.Access("authorize session", err)
	}

	var result *session.Session
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.sessions.Lock(tx, sessionID)
		if err != nil {
			return apperr.Dependency("lock evaluated session", err)
		}

		if err := current.ExpectVersion(expected); err != nil {
			return apperr.Domain("evaluation session version", err)
		}

		if err := current.RequireEvaluation(); err != nil {
			return apperr.Domain("evaluation state", err)
		}

		source, err := s.revisions.GetByID(tx, current.RevisionID)
		if err != nil {
			return apperr.Dependency("read scoring revision", err)
		}

		attempts, err := s.submissions.ListLatest(tx, current.ID)
		if err != nil {
			return apperr.Dependency("read scoring attempts", err)
		}

		reviews, err := s.reviews.List(tx, current.ID)
		if err != nil {
			return apperr.Dependency("read scoring reviews", err)
		}

		now := s.clock.Now().UTC()
		evaluated, err := s.calculator.Calculate(current, source, attempts, reviews, now)
		if err != nil {
			return apperr.Domain("calculate score", err)
		}

		if err := current.ApplyEvaluation(source, evaluated, now); err != nil {
			return apperr.Domain("apply evaluation", err)
		}

		if err := s.sessions.Update(tx, current, expected); err != nil {
			return apperr.Dependency("save evaluation", err)
		}

		payload, err := s.encoder.Encode(event.AssessmentCompleted{
			SessionID:        current.ID,
			RevisionID:       current.RevisionID,
			CandidateID:      current.CandidateID,
			ApplicationID:    current.ApplicationID,
			ScoreBasisPoints: evaluated.Score(),
			IsPassed:         evaluated.Passed(),
			AlgorithmVersion: evaluated.AlgorithmVersion(),
			Version:          current.Version,
			EvaluatedAt:      evaluated.EvaluatedAt(),
		})
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentCompleted", err)
		}

		if err := s.outbox.Create(
			tx, s.ids.New(), s.ids.New(), current.ID,
			"AssessmentSession", "AssessmentCompleted",
			current.Version, payload, now,
		); err != nil {
			return apperr.Dependency("save AssessmentCompleted event", err)
		}

		result = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("calculate score transaction", err)
	}

	return result, nil
}
