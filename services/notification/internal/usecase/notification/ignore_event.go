package notification

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

func (s *Service) IgnoreEvent(ctx context.Context, consumer string, eventID uuid.UUID, hash string) error {
	if consumer == "" || eventID == uuid.Nil || hash == "" {
		return apperr.Wrap("identify ignored event", domain.ErrInvalid)
	}
	err := s.events.Apply(
		ctx,
		source.Receipt{Consumer: consumer, EventID: eventID, Hash: hash, Outcome: "IGNORED", ProcessedAt: s.clock.Now()},
		func(context.Context) error { return nil },
	)
	return apperr.Wrap("record ignored event", err)
}
