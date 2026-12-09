package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) GetPipelineHistory(ctx context.Context, id, actorID uuid.UUID) (result *readmodel.PipelineHistory, resultErr error) {
	if id == uuid.Nil {
		return nil, apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyID)
	}
	if actorID == uuid.Nil {
		return nil, apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if err := s.authorizer.CanViewApplication(ctx, actorID, id); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("application_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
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
		history, err := s.appRepo.History(txCtx, id)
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
		result = &readmodel.PipelineHistory{Application: app, Transitions: history}

		return nil
	})
	if resultErr != nil {
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			resultErr = apperr.Unavailable("application_transaction_failed", "could not save hiring changes", resultErr)
		}
	}
	return result, resultErr
}
