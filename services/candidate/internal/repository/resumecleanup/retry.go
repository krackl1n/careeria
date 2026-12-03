package resumecleanup

import (
	"context"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const retryQuery = `
UPDATE public.resume_cleanup_jobs
SET status = 'PENDING',
    lease_token = NULL,
    lease_until = NULL,
    next_attempt_at = $4,
    last_error = $5,
    updated_at = $3
WHERE id = $1
    AND lease_token = $2
    AND status = 'PROCESSING'
    AND lease_until > $3
`

func (r *PostgresRepository) Retry(ctx context.Context, id, token uuid.UUID, now, next time.Time, code string) error {
	if id == uuid.Nil || token == uuid.Nil || now.IsZero() || next.Before(now) || len(code) < 1 || len(code) > 64 {
		return domain.ErrInvalid
	}

	for _, c := range code {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return domain.ErrInvalid
		}
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, retryQuery, id, token, now, next, code)
	if err != nil {
		return pgutil.Error("retry resume cleanup", err)
	}

	if tag.RowsAffected() != 1 {
		return domain.ErrConflict
	}

	return nil
}
