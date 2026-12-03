package vacancy

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	events "github.com/krackl1n/careeria/services/vacancy/internal/event"
)

func (s *Service) recordEvent(ctx context.Context, factory events.Factory, entity *domain.Vacancy) error {
	instance := factory(events.Metadata{
		EventID:    s.ids.New(),
		OccurredAt: entity.UpdatedAt,
	}, entity)
	message, err := events.NewMessage(s.ids.New(), instance)
	if err != nil {
		return fmt.Errorf("marshal vacancy event: %w", err)
	}

	if err := s.outbox.Create(ctx, message); err != nil {
		return fmt.Errorf("write vacancy event: %w", err)
	}

	return nil
}
