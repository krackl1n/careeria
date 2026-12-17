package message

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Message, error) {
	entities, err := r.GetMany(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("message.GetByID: %w", errorsdomain.ErrNotFound)
	}

	return entities[0], nil
}
