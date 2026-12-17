package sendoperation

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Operation, error) {
	entities, err := r.GetMany(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("sendoperation.GetByID: %w", errorsdomain.ErrNotFound)
	}

	return entities[0], nil
}
