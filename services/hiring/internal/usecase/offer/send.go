package offer

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) SendOffer(ctx context.Context, id uuid.UUID, actorID uuid.UUID, expected int64) (resultErr error) {
	if id == uuid.Nil {
		return apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", o.ErrEmptyID)
	}
	if actorID == uuid.Nil {
		return apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	existing, err := s.offerRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, o.ErrNotFound) {
			return apperr.NotFound("offer_not_found", "offer was not found", fmt.Errorf("read offer: %w", err))
		}
		if errors.Is(err, o.ErrVersionConflict) {
			return apperr.New(
				apperr.TypeAborted,
				"offer_version_conflict",
				"resource version changed",
				fmt.Errorf("read offer: %w", err),
			)
		}
		if errors.Is(err, o.ErrActiveOfferExists) {
			return apperr.Conflict("offer_already_active", "an active resource already exists", fmt.Errorf("read offer: %w", err))
		}
		return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", fmt.Errorf("read offer: %w", err))
	}
	if err := s.authorizer.CanManageOffer(ctx, actorID, existing.ApplicationID); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return apperr.Forbidden("offer_forbidden", "actor cannot perform this action", err)
		}
		return apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	resultErr = s.txManager.Do(ctx, func(txCtx context.Context) error {
		app, err := s.appRepo.Lock(txCtx, existing.ApplicationID)
		if err != nil {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound("application_not_found", "application was not found", fmt.Errorf("lock application: %w", err))
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(
					apperr.TypeAborted,
					"application_version_conflict",
					"resource version changed",
					fmt.Errorf("lock application: %w", err),
				)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict(
					"application_already_active",
					"an active resource already exists",
					fmt.Errorf("lock application: %w", err),
				)
			}
			return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", fmt.Errorf("lock application: %w", err))
		}
		of, err := s.offerRepo.Lock(txCtx, id)
		if err != nil {
			if errors.Is(err, o.ErrNotFound) {
				return apperr.NotFound("offer_not_found", "offer was not found", fmt.Errorf("lock offer: %w", err))
			}
			if errors.Is(err, o.ErrVersionConflict) {
				return apperr.New(
					apperr.TypeAborted,
					"offer_version_conflict",
					"resource version changed",
					fmt.Errorf("lock offer: %w", err),
				)
			}
			if errors.Is(err, o.ErrActiveOfferExists) {
				return apperr.Conflict("offer_already_active", "an active resource already exists", fmt.Errorf("lock offer: %w", err))
			}
			return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", fmt.Errorf("lock offer: %w", err))
		}
		if of.ApplicationID != app.ID {
			return apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", o.ErrEmptyApplicationID)
		}
		if err := of.ExpectVersion(expected); err != nil {
			return apperr.New(apperr.TypeAborted, "offer_version_conflict", "resource version changed", err)
		}
		if app.CurrentStage != a.StageOfferPending {
			return apperr.Conflict(
				"offer_invalid_state",
				"operation is not allowed in the current state",
				a.ErrInvalidStageTransition,
			)
		}
		interviews, err := s.interviews.ListByApplicationID(txCtx, app.ID)
		if err != nil {
			if errors.Is(err, interviewdomain.ErrNotFound) {
				return apperr.NotFound("interview_not_found", "interview was not found", fmt.Errorf("read offer evidence: %w", err))
			}
			if errors.Is(err, interviewdomain.ErrVersionConflict) {
				return apperr.New(
					apperr.TypeAborted,
					"interview_version_conflict",
					"resource version changed",
					fmt.Errorf("read offer evidence: %w", err),
				)
			}
			return apperr.Unavailable(
				"offer_storage_failed",
				"hiring storage operation failed",
				fmt.Errorf("read offer evidence: %w", err),
			)
		}
		if err := s.eligibility.CanPrepareOffer(app, interviews); err != nil {
			return apperr.Conflict("offer_not_eligible", "a completed interview with feedback is required at the offer stage", err)
		}

		now := s.clock.Now().UTC()
		if err := of.Send(now); err != nil {
			return apperr.Conflict("offer_invalid_state", "operation is not allowed in the current state", err)
		}
		if err := s.offerRepo.Update(txCtx, of, expected); err != nil {
			if errors.Is(err, o.ErrNotFound) {
				return apperr.NotFound("offer_not_found", "offer was not found", err)
			}
			if errors.Is(err, o.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "offer_version_conflict", "resource version changed", err)
			}
			if errors.Is(err, o.ErrActiveOfferExists) {
				return apperr.Conflict("offer_already_active", "an active resource already exists", err)
			}
			return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", err)
		}
		{
			message, eventErr := s.eventFactory.Create(
				o.EventTypeOfferSent,
				o.AggregateTypeJobOffer,
				of.ID,
				&of.Version,
				o.OfferSentPayload{OfferID: of.ID, SentAt: now, ExpiresAt: of.ExpiresAt},
				now,
			)
			if eventErr != nil {
				return apperr.Internal("offer_event_failed", "could not prepare hiring event", fmt.Errorf("create event: %w", eventErr))
			}
			if err := s.outboxRepo.Save(txCtx, message); err != nil {
				return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", fmt.Errorf("save event: %w", err))
			}
		}
		return nil
	})
	if resultErr != nil {
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			return apperr.Unavailable("offer_transaction_failed", "could not save hiring changes", resultErr)
		}
		return resultErr
	}
	return nil
}
