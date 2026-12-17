package recipient

import (
	"context"
	"errors"
	"fmt"

	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/usecase/apperr"
)

func (s *Service) GetEmail(ctx context.Context, id identity.ID) (identity.EmailAddress, error) {
	if !id.IsValid() {
		return "", apperr.New(apperr.InvalidArgument, "identity_recipient_invalid", "recipient identity ID is invalid", nil)
	}
	entity, err := s.identities.Get(ctx, id)
	if errors.Is(err, identity.ErrNotFound) {
		return "", apperr.New(apperr.NotFound, "identity_recipient_not_found", "recipient identity was not found", err)
	}
	if err != nil {
		kind := apperr.Unavailable
		if errors.Is(err, context.Canceled) {
			kind = apperr.Canceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			kind = apperr.DeadlineExceeded
		}
		return "", apperr.New(
			kind,
			"identity_recipient_lookup_failed",
			"recipient identity could not be loaded",
			fmt.Errorf("get recipient identity: %w", err),
		)
	}
	email, err := entity.RecipientEmail()
	switch {
	case errors.Is(err, identity.ErrNotFound), errors.Is(err, identity.ErrEmailNotFound):
		return "", apperr.New(apperr.NotFound, "identity_recipient_email_not_found", "recipient email was not found", err)
	case errors.Is(err, identity.ErrInvalidStatus), errors.Is(err, identity.ErrEmailUnverified):
		return "", apperr.New(apperr.FailedPrecondition, "identity_recipient_email_unavailable", "recipient has no usable primary email", err)
	case err != nil:
		return "", apperr.New(apperr.Internal, "identity_recipient_email_failed", "recipient email could not be resolved", err)
	}
	return email, nil
}
