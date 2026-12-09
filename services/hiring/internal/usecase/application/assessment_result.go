package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) HandleAssessmentResult(ctx context.Context, id, actorID uuid.UUID, expected int64, score int, passed bool) (resultErr error) {
	if id == uuid.Nil {
		return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyID)
	}
	if actorID == uuid.Nil {
		return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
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
			return apperr.Unavailable("application_storage_failed", "hiring storage operation failed", err)
		}
		if app.CurrentStage != a.StageTechAssessment {
			return nil
		}
		if err := app.ExpectVersion(expected); err != nil {
			return apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
		}
		now := s.clock.Now().UTC()
		from := app.CurrentStage
		if passed {
			if err := app.AdvanceFromAssessment(score, actorID, now); err != nil {
				return apperr.Conflict("application_invalid_state", "operation is not allowed in the current state", err)
			}
		} else {
			reason, err := a.NewRejectReason(a.RejectCodeAssessmentFailed, fmt.Sprintf("assessment score %d", score))
			if err != nil {
				return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", err)
			}
			if err := app.Reject(reason, actorID, now); err != nil {
				return apperr.Conflict("application_invalid_state", "operation is not allowed in the current state", err)
			}
		}
		if err := s.appRepo.Update(txCtx, app, expected); err != nil {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound("application_not_found", "application was not found", err)
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict("application_already_active", "an active resource already exists", err)
			}
			return apperr.Unavailable("application_storage_failed", "hiring storage operation failed", err)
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
					Reason:        "assessment result",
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
