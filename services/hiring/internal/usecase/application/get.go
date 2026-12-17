package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) GetApplication(ctx context.Context, id, actorID uuid.UUID) (result *a.JobApplication, resultErr error) {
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
	value, err := s.appRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, a.ErrNotFound) {
			return nil, apperr.NotFound("application_not_found", "application was not found", err)
		}
		return nil, apperr.Unavailable("application_storage_failed", "hiring storage operation failed", err)
	}
	return value, nil
}
