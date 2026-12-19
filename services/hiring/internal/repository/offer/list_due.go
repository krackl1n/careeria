package offer

import (
	"context"
	"github.com/google/uuid"
	"time"
)

type Due struct {
	ID      uuid.UUID
	Version int64
}

// ExpireOffer locks and rechecks the application and offer before writing.
func (r *PostgresRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]Due, error) {
	rows, err := r.client.Executor(ctx).Query(ctx, `SELECT id,version FROM public.job_offers
 WHERE status='SENT' AND expires_at <= $1 ORDER BY expires_at,id LIMIT $2`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Due
	for rows.Next() {
		var item Due
		if err := rows.Scan(&item.ID, &item.Version); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
