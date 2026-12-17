package sendoperation

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
	"time"
)

func (r *PostgresRepository) UpdateRecoveryMany(ctx context.Context, operations []*domain.Operation, expected []int64) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("sendoperation.UpdateRecoveryMany: %w", repository.ErrTransactionRequired)
	}
	if len(operations) != len(expected) {
		return repository.ErrInvalid
	}
	if len(operations) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(operations))
	versions := make([]int64, len(operations))
	times := make([]time.Time, len(operations))
	for i, o := range operations {
		if o == nil || o.Version != expected[i]+1 {
			return repository.ErrInvalid
		}
		ids[i] = o.ID
		versions[i] = o.Version
		times[i] = o.UpdatedAt
	}
	const query = `UPDATE public.message_send_operations o SET version=v.version, updated_at=v.updated_at
 FROM unnest($1::uuid[],$2::bigint[],$3::bigint[],$4::timestamptz[]) AS v(id,expected,version,updated_at)
 WHERE o.id=v.id AND o.version=v.expected AND o.updated_at<=v.updated_at`
	tag, err := r.client.Executor(ctx).Exec(ctx, query, ids, expected, versions, times)
	if err != nil {
		return repository.Errors.Translate("sendoperation.UpdateRecoveryMany", err)
	}
	if tag.RowsAffected() != int64(len(operations)) {
		return fmt.Errorf("sendoperation.UpdateRecoveryMany: %w", errorsdomain.ErrConflict)
	}
	return nil
}
