package vacancy

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func (s *Service) Reactivate(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	var entity *domain.Vacancy
	err := s.transactions.Do(ctx, func(txCtx context.Context) error {
		var err error
		entity, err = s.repository.Get(txCtx, id)
		if err != nil {
			return err
		}
		if err := entity.ExpectVersion(version); err != nil {
			return err
		}
		if err := entity.Reactivate(s.clock.Now()); err != nil {
			return err
		}
		if err := s.repository.Update(txCtx, entity, version); err != nil {
			return err
		}
		return s.events.Publish(txCtx, "vacancy.restored", entity)
	})
	if err != nil {
		return nil, fmt.Errorf("Reactivate vacancy: %w", err)
	}
	return entity, nil
}
