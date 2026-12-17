package notification

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) GetRecipientEmail(ctx context.Context, id uuid.UUID) (recipient.Email, error) {
	if id == uuid.Nil {
		return recipient.Email{}, apperr.Wrap("recipient identity", domain.ErrInvalid)
	}
	result, err := s.recipients.GetEmail(ctx, id)
	if err != nil {
		return recipient.Email{}, apperr.Wrap("resolve recipient email", err)
	}
	return result, nil
}
