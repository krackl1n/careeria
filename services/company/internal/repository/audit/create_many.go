package audit

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) CreateMany(
	ctx context.Context,
	ids, companyIDs, subjectIDs []uuid.UUID,
	actorID uuid.UUID,
	action string,
	now time.Time,
) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("save batch: %w", repository.ErrTransactionRequired)
	}

	if len(ids) != len(companyIDs) || len(ids) != len(subjectIDs) {
		return fmt.Errorf("save audit batch: %w", repository.ErrInvalid)
	}

	if len(ids) == 0 {
		return nil
	}

	const query = `
INSERT INTO public.company_audit_events(id,company_id,subject_id,actor_id,action,occurred_at)
SELECT
    input.id,
    input.company_id,
    input.subject_id,
    $4,
    $5,
    $6
FROM UNNEST($1::uuid[],$2::uuid[],$3::uuid[]) AS input(id,company_id,subject_id)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, ids, companyIDs, subjectIDs, actorID, action, now)
	return repository.Errors.Translate("save audit batch", err)
}
