package attachmentcleanup

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Job, expected []int64) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("attachmentcleanup.UpdateMany: %w", repository.ErrTransactionRequired)
	}

	if len(entities) != len(expected) {
		return fmt.Errorf("attachmentcleanup.UpdateMany: %w", repository.ErrInvalid)
	}

	if len(entities) == 0 {
		return nil
	}

	const query = `
UPDATE public.attachment_cleanup_jobs
SET
    state = $8,
    attempts = $9,
    next_attempt_at = $11,
    lease_token = $12,
    lease_until = $13,
    last_error_code = $14,
    version = $15,
    updated_at = $17
WHERE id = $1 AND version = $18
    AND file_id IS NOT DISTINCT FROM $2
    AND message_id IS NOT DISTINCT FROM $3
    AND binding_id IS NOT DISTINCT FROM $4
    AND bind_operation_id IS NOT DISTINCT FROM $5
    AND release_operation_id IS NOT DISTINCT FROM $6
    AND reason IS NOT DISTINCT FROM $7
    AND not_before IS NOT DISTINCT FROM $10
    AND created_at IS NOT DISTINCT FROM $16
    AND updated_at <= $17
`
	batch := &pgx.Batch{}
	seen := map[uuid.UUID]bool{}
	for i, e := range entities {
		if e == nil || expected[i] < 1 || e.Version <= expected[i] || seen[e.ID] {
			return fmt.Errorf("attachmentcleanup.UpdateMany: %w", repository.ErrInvalid)
		}

		seen[e.ID] = true
		batch.Queue(
			query,
			e.ID,
			e.FileID,
			e.MessageID,
			e.BindingID,
			e.BindOperationID,
			e.ReleaseOperationID,
			e.Reason,
			string(e.State),
			e.Attempts,
			e.NotBefore,
			postgres.OptionalTime(e.NextAttemptAt),
			postgres.OptionalUUID(e.LeaseToken),
			postgres.OptionalTime(e.LeaseUntil),
			optionalText(e.LastErrorCode),
			e.Version,
			e.CreatedAt,
			e.UpdatedAt,
			expected[i],
		)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("attachmentcleanup.UpdateMany", err)
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("attachmentcleanup.UpdateMany: %w", errorsdomain.ErrConflict)
		}
	}

	return repository.Errors.Translate("attachmentcleanup.UpdateMany", results.Close())
}
