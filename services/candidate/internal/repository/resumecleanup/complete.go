package resumecleanup

import (
	"context"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const completeQuery = `
UPDATE public.resume_cleanup_jobs
SET status = 'DONE',
    lease_token = NULL,
    lease_until = NULL,
    next_attempt_at = NULL,
    last_error = NULL,
    updated_at = $3
WHERE id = $1
    AND lease_token = $2
    AND status = 'PROCESSING'
    AND lease_until > $3
`

func (r *PostgresRepository) Complete(ctx context.Context, id, token uuid.UUID, now time.Time) error {
	if id == uuid.Nil || token == uuid.Nil || now.IsZero() {
		return domain.ErrInvalid
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, completeQuery, id, token, now)
	if err != nil {
		return pgutil.Error("complete resume cleanup", err)
	}

	if tag.RowsAffected() != 1 {
		return domain.ErrConflict
	}

	return nil
}
