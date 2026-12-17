package sessionexecution

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) SubmitManualReview(
	ctx context.Context,
	actorID, sessionID, requestID uuid.UUID,
	expected int64,
	scores []grading.ReviewScore,
	feedback string,
) (*review.Review, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return nil, 0, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ReviewSession); err != nil {
		return nil, 0, apperr.Access("authorize session", err)
	}

	if requestID == uuid.Nil {
		return nil, 0, apperr.Domain("review request ID", domain.ErrInvalid)
	}

	hash, err := s.hasher.HashReview(actorID, sessionID, scores, feedback)
	if err != nil {
		return nil, 0, apperr.New(apperr.Internal, "assessment_request_hash_failed", "could not hash review attributes", err)
	}

	var result *review.Review
	var version int64
	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			current, err := s.sessions.Lock(tx, sessionID)
			if err != nil {
				return apperr.Dependency("lock reviewed session", err)
			}

			id, stored, err := s.requests.GetReview(tx, requestID)
			if err == nil {
				if stored != hash {
					return apperr.New(apperr.AlreadyExists, "assessment_request_reused", "creation key was used with different attributes", nil)
				}

				result, err = s.reviews.GetByID(tx, sessionID, id)
				if err != nil {
					return apperr.Dependency("read submitted review", err)
				}

				version = current.Version
				return nil
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return apperr.Dependency("read review receipt", err)
			}

			if err := current.ExpectVersion(expected); err != nil {
				return apperr.Domain("reviewed session version", err)
			}

			source, err := s.revisions.GetByID(tx, current.RevisionID)
			if err != nil {
				return apperr.Dependency("read review rubric", err)
			}

			now := s.clock.Now().UTC()
			result, err = review.New(s.ids.New(), current, source, actorID, scores, feedback, now)
			if err != nil {
				return apperr.Domain("submit review", err)
			}

			if err := current.RecordReview(actorID, now); err != nil {
				return apperr.Domain("record review", err)
			}

			if err := s.sessions.Update(tx, current, expected); err != nil {
				return apperr.Dependency("save review guard", err)
			}

			if err := s.reviews.Create(tx, result, requestID, hash); err != nil {
				return apperr.Dependency("save review", err)
			}

			payload, err := s.encoder.Encode(event.ManualReviewSubmitted{
				SessionID:          current.ID,
				ReviewID:           result.ID,
				ReviewerIdentityID: actorID,
				Version:            result.Version,
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode ManualReviewSubmitted", err)
			}

			if err := s.outbox.Create(
				tx, s.ids.New(), s.ids.New(), result.ID,
				"ManualReview", "ManualReviewSubmitted",
				result.Version, payload, now,
			); err != nil {
				return apperr.Dependency("save ManualReviewSubmitted event", err)
			}

			version = current.Version
			return nil
		})
	})
	if err != nil {
		return nil, 0, apperr.Dependency("submit review transaction", err)
	}

	return result, version, nil
}
