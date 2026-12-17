package offer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) CreateOffer(
	ctx context.Context,
	id, actorID uuid.UUID,
	expectedApplication int64,
	compensation int64,
	currency o.Currency,
	grade string,
	expiresAt time.Time,
) (result uuid.UUID, resultErr error) {
	if id == uuid.Nil {
		return uuid.Nil, apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", o.ErrEmptyApplicationID)
	}
	if actorID == uuid.Nil {
		return uuid.Nil, apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if err := s.authorizer.CanManageOffer(ctx, actorID, id); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return uuid.Nil, apperr.Forbidden("offer_forbidden", "actor cannot perform this action", err)
		}
		return uuid.Nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	resultErr = s.txManager.Do(ctx, func(txCtx context.Context) error {
		app, err := s.appRepo.Lock(txCtx, id)
		if err != nil {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound("application_not_found", "application was not found", err)
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict("application_already_active", "an active resource already exists", err)
			}
			return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", err)
		}
		if err := app.ExpectVersion(expectedApplication); err != nil {
			return apperr.New(apperr.TypeAborted, "offer_version_conflict", "resource version changed", err)
		}

		interviews, err := s.interviews.ListByApplicationID(txCtx, id)
		if err != nil {
			if errors.Is(err, interviewdomain.ErrNotFound) {
				return apperr.NotFound("interview_not_found", "interview was not found", err)
			}
			if errors.Is(err, interviewdomain.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
			}
			return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", err)
		}
		if err := s.eligibility.CanPrepareOffer(app, interviews); err != nil {
			return apperr.Conflict("offer_not_eligible", "a completed interview with feedback is required at the offer stage", err)
		}
		existing, err := s.offerRepo.GetActiveByApplicationID(txCtx, id)
		if err != nil && !errors.Is(err, o.ErrNotFound) {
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
		if existing != nil {
			return apperr.Conflict("offer_already_active", "an active resource already exists", o.ErrActiveOfferExists)
		}
		now := s.clock.Now().UTC()
		of, err := o.Create(s.idGen.New(), id, compensation, currency, grade, expiresAt, now)
		if err != nil {
			return apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", err)
		}
		from := app.CurrentStage
		if app.CurrentStage != a.StageOfferPending {
			if err := app.MarkOfferPending(actorID, now); err != nil {
				return apperr.Conflict("offer_invalid_state", "operation is not allowed in the current state", err)
			}
		}
		if app.Version != expectedApplication {
			if err := s.appRepo.Update(txCtx, app, expectedApplication); err != nil {
				if errors.Is(err, a.ErrNotFound) {
					return apperr.NotFound("application_not_found", "application was not found", err)
				}
				if errors.Is(err, a.ErrVersionConflict) {
					return apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
				}
				if errors.Is(err, a.ErrActiveApplicationExists) {
					return apperr.Conflict("application_already_active", "an active resource already exists", err)
				}
				return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", err)
			}
		}
		if err := s.offerRepo.Create(txCtx, of); err != nil {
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
				o.EventTypeOfferCreated,
				o.AggregateTypeJobOffer,
				of.ID,
				&of.Version,
				o.OfferCreatedPayload{
					OfferID:       of.ID,
					ApplicationID: id,
					Compensation:  compensation,
					Currency:      currency,
					Grade:         grade,
					ExpiresAt:     expiresAt,
					CreatedAt:     now,
				},
				now,
			)
			if eventErr != nil {
				return apperr.Internal("offer_event_failed", "could not prepare hiring event", fmt.Errorf("create event: %w", eventErr))
			}
			if err := s.outboxRepo.Save(txCtx, message); err != nil {
				return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", fmt.Errorf("save event: %w", err))
			}
		}
		if app.Version != expectedApplication {
			message, eventErr := s.eventFactory.Create(
				a.EventTypeStageChanged,
				a.AggregateTypeJobApplication,
				app.ID,
				&app.Version,
				a.StageChangedPayload{
					ApplicationID: app.ID,
					FromStage:     from,
					ToStage:       app.CurrentStage,
					ChangedBy:     actorID,
					ChangedAt:     now,
					Reason:        "offer created",
				},
				now,
			)
			if eventErr != nil {
				return apperr.Internal("offer_event_failed", "could not prepare hiring event", fmt.Errorf("create event: %w", eventErr))
			}
			if err := s.outboxRepo.Save(txCtx, message); err != nil {
				return apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", fmt.Errorf("save event: %w", err))
			}
		}
		result = of.ID
		return nil
	})
	if resultErr != nil {
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			resultErr = apperr.Unavailable("offer_transaction_failed", "could not save hiring changes", resultErr)
		}
		return uuid.Nil, resultErr
	}
	return result, nil
}
