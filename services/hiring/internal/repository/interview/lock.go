package interview

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Interview, error) {
	const query = `
SELECT id
FROM public.interviews
WHERE id=$1
FOR UPDATE
`
	var locked uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, query, id).Scan(&locked); err != nil {
		return nil, databaseErrors.Translate("interview.Lock", err)
	}
	entity, err := r.GetByID(ctx, locked)
	if err != nil {
		return nil, fmt.Errorf("interview.Lock: %w", err)
	}
	return entity, nil
}
