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

func (s *Service) ListApplications(ctx context.Context, actor, candidate, vacancy, after uuid.UUID) ([]*a.JobApplication, uuid.UUID, error) {
	if actor == uuid.Nil || (candidate == uuid.Nil) == (vacancy == uuid.Nil) {
		return nil, uuid.Nil, apperr.InvalidArgument("application_invalid_scope", "one scope is required", a.ErrEmptyID)
	}
	const size = 50
	var result []*a.JobApplication
	for {
		items, err := s.appRepo.ListScoped(ctx, candidate, vacancy, after, size+1)
		if err != nil {
			return nil, uuid.Nil, apperr.Unavailable("application_storage_failed", "hiring storage operation failed", err)
		}
		for _, item := range items {
			err = s.authorizer.CanViewApplication(ctx, actor, item.ID)
			if errors.Is(err, accessdomain.ErrDenied) {
				continue
			}
			if err != nil {
				return nil, uuid.Nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
			}
			if len(result) == size {
				return result, result[size-1].ID, nil
			}
			result = append(result, item)
		}
		if len(items) <= size {
			return result, uuid.Nil, nil
		}
		after = items[len(items)-1].ID
	}
}
