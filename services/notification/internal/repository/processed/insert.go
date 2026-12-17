package processed

import (
	"context"
	"fmt"

	errorsdomain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Insert(ctx context.Context, e source.Receipt) (bool, error) {
	const query = `
INSERT INTO public.processed_events (
    consumer, source_event_id, source_hash, outcome, processed_at
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (consumer, source_event_id) DO NOTHING
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query, e.Consumer, e.EventID, e.Hash, e.Outcome, e.ProcessedAt)
	if err != nil {
		return false, repository.Errors.Translate("record notification source event", err)
	}
	if tag.RowsAffected() == 1 {
		return true, nil
	}
	const existing = `
SELECT source_hash
FROM public.processed_events
WHERE consumer = $1 AND source_event_id = $2
`
	var hash string
	if err := r.client.Executor(ctx).QueryRow(ctx, existing, e.Consumer, e.EventID).Scan(&hash); err != nil {
		return false, repository.Errors.Translate("read notification source event", err)
	}
	if hash != e.Hash {
		return false, fmt.Errorf("source event ID was reused: %w", errorsdomain.ErrAlreadyExists)
	}
	return false, nil
}
