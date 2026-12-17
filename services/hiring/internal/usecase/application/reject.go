package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) RejectApplication(ctx context.Context, id, actorID uuid.UUID, expected int64, code a.RejectCode, comment string) (resultErr error) {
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
		reject, err := a.NewRejectReason(code, comment)
		if err != nil {
			return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", err)
		}
		if err := app.Reject(reject, actorID, now); err != nil {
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
				a.EventTypeApplicationRejected,
				a.AggregateTypeJobApplication,
				app.ID,
				&app.Version,
				a.ApplicationRejectedPayload{ApplicationID: app.ID, FromStage: from, RejectReason: reject, RejectedBy: actorID, RejectedAt: now},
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
