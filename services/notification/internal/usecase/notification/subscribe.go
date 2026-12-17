package notification

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) Subscribe(ctx context.Context, actor uuid.UUID) (readmodel.Subscription, error) {
	if actor == uuid.Nil {
		return nil, apperr.New(apperr.Unauthorized, "notification_identity_required", "trusted identity is required", nil)
	}
	if err := ctx.Err(); err != nil {
		return nil, apperr.Wrap("subscribe to inbox", err)
	}
	sub, err := s.streams.Subscribe(actor)
	if errors.Is(err, domain.ErrLimit) {
		return nil, apperr.New(apperr.Unavailable, "notification_stream_capacity", "notification stream capacity is reached", err)
	}
	if err != nil {
		return nil, apperr.Wrap("subscribe to inbox", err)
	}
	return sub, nil
}
