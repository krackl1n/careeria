package sendoperation

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockRecoverable(ctx context.Context, before time.Time, limit int) ([]*domain.Operation, error) {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return nil, fmt.Errorf("sendoperation.LockRecoverable: %w", repository.ErrTransactionRequired)
	}

	if limit < 1 || limit > 1000 || before.IsZero() {
		return nil, fmt.Errorf("sendoperation.LockRecoverable: %w", repository.ErrInvalid)
	}

	const query = `
SELECT o.id
FROM public.message_send_operations o
WHERE o.updated_at <= $1 AND (o.status IN ('PREPARING','READY')
 OR (o.status='FAILED' AND EXISTS (SELECT 1
FROM public.send_operation_reservations r
WHERE r.operation_id = o.id AND r.status<>'RELEASED')))
ORDER BY o.updated_at,o.id
LIMIT $2
FOR UPDATE OF o SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, before, limit)
	if err != nil {
		return nil, repository.Errors.Translate("sendoperation.LockRecoverable", err)
	}

	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, repository.Errors.Translate("sendoperation.LockRecoverable", err)
		}

		ids = append(ids, id)
	}

	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, repository.Errors.Translate("sendoperation.LockRecoverable", err)
	}

	return r.GetMany(ctx, ids)
}
