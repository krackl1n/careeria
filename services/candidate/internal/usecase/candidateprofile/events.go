package candidateprofile

import (
	"context"

	"github.com/google/uuid"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) recordEvent(ctx context.Context, factory events.Factory, id uuid.UUID, version int64) error {
	instance := factory(events.Metadata{
		EventID:    s.deps.IDs.New(),
		OccurredAt: s.now(),
	}, id, version)
	message, err := events.NewMessage(s.deps.IDs.New(), instance)
	if err != nil {
		return err
	}

	return s.deps.Outbox.Create(ctx, message)
}
