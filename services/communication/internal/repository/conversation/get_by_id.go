package conversation

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Conversation, error) {
	entities, err := r.GetMany(ctx, []uuid.UUID{id})
	if err != nil {
		return nil, err
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("conversation.GetByID: %w", errorsdomain.ErrNotFound)
	}

	return entities[0], nil
}
