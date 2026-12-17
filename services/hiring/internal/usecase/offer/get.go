package offer

import (
	"context"
	"errors"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	d "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) GetOffer(ctx context.Context, id, actor uuid.UUID) (result *d.JobOffer, resultErr error) {
	if id == uuid.Nil {
		return nil, apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", d.ErrEmptyID)
	}
	if actor == uuid.Nil {
		return nil, apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	of, err := s.offerRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, d.ErrNotFound) {
			return nil, apperr.NotFound("offer_not_found", "offer was not found", err)
		}
		if errors.Is(err, d.ErrVersionConflict) {
			return nil, apperr.New(apperr.TypeAborted, "offer_version_conflict", "resource version changed", err)
		}
		if errors.Is(err, d.ErrActiveOfferExists) {
			return nil, apperr.Conflict("offer_already_active", "an active resource already exists", err)
		}
		return nil, apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", err)
	}
	if err := s.authorizer.CanViewOffer(ctx, actor, of.ApplicationID); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("offer_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	return of, nil
}

func (s *Service) GetOfferByApplication(ctx context.Context, id, actor uuid.UUID) (result *d.JobOffer, resultErr error) {
	if id == uuid.Nil {
		return nil, apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", d.ErrEmptyApplicationID)
	}
	if actor == uuid.Nil {
		return nil, apperr.InvalidArgument("offer_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if err := s.authorizer.CanViewOffer(ctx, actor, id); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("offer_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	value, err := s.offerRepo.GetByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, d.ErrNotFound) {
			return nil, apperr.NotFound("offer_not_found", "offer was not found", err)
		}
		return nil, apperr.Unavailable("offer_storage_failed", "hiring storage operation failed", err)
	}
	return value, nil
}
