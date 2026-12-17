package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) ChangeStage(ctx context.Context, id, actorID uuid.UUID, expected int64, target a.PipelineStage, reason string) (resultErr error) {
	if id == uuid.Nil {
		return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyID)
	}
	if actorID == uuid.Nil {
		return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if err := s.authorizer.CanManageApplication(ctx, actorID, id); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return apperr.Forbidden("application_forbidden", "actor cannot perform this action", err)
		}
		return apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	resultErr = s.txManager.Do(ctx, func(txCtx context.Context) error {
		app, err := s.appRepo.Lock(txCtx, id)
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
			return apperr.Unavailable(
				"application_storage_failed",
				"hiring storage operation failed",
				fmt.Errorf("lock application: %w", err),
			)
		}
		if err := app.ExpectVersion(expected); err != nil {
			return apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
		}
		from := app.CurrentStage
		now := s.clock.Now().UTC()
		if target == a.StageOfferPending {
			interviews, err := s.interviewRepo.ListByApplicationID(txCtx, id)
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
					"application_storage_failed",
					"hiring storage operation failed",
					fmt.Errorf("read offer evidence: %w", err),
				)
			}
			if err := s.offerPolicy.CanInitiateOffer(app, interviews); err != nil {
				return apperr.Conflict("offer_not_eligible", "a completed interview with feedback is required at the offer stage", err)
			}
		}
		if err := app.ChangeStage(target, actorID, reason, now); err != nil {
			return apperr.Conflict("application_invalid_state", "operation is not allowed in the current state", err)
		}
		if err := s.appRepo.Update(txCtx, app, expected); err != nil {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound("application_not_found", "application was not found", fmt.Errorf("update application: %w", err))
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(
					apperr.TypeAborted,
					"application_version_conflict",
					"resource version changed",
					fmt.Errorf("update application: %w", err),
				)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict(
					"application_already_active",
					"an active resource already exists",
					fmt.Errorf("update application: %w", err),
				)
			}
			return apperr.Unavailable(
				"application_storage_failed",
				"hiring storage operation failed",
				fmt.Errorf("update application: %w", err),
			)
		}
		{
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
					Reason:        reason,
				},
				now,
			)
			if eventErr != nil {
				return apperr.Internal(
					"application_event_failed",
					"could not prepare hiring event",
					fmt.Errorf("create event: %w", eventErr),
				)
			}
			if err := s.outboxRepo.Save(txCtx, message); err != nil {
				return apperr.Unavailable("application_storage_failed", "hiring storage operation failed", fmt.Errorf("save event: %w", err))
			}
		}
		return nil
	})
	if resultErr != nil {
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			return apperr.Unavailable("application_transaction_failed", "could not save hiring changes", resultErr)
		}
		return resultErr
	}
	return nil
}
