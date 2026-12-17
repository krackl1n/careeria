package attachmentcleanup

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) CreateMany(ctx context.Context, entities []*domain.Job) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("attachmentcleanup.CreateMany: %w", repository.ErrTransactionRequired)
	}

	if len(entities) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	seen := map[uuid.UUID]bool{}
	const query = `
INSERT INTO public.attachment_cleanup_jobs (
    id,
    file_id,
    message_id,
    binding_id,
    bind_operation_id,
    release_operation_id,
    reason,
    state,
    attempts,
    not_before,
    next_attempt_at,
    lease_token,
    lease_until,
    last_error_code,
    version,
    created_at,
    updated_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16,
    $17
)
`
	for _, e := range entities {
		if e == nil || e.Version != 1 || seen[e.ID] {
			return fmt.Errorf("attachmentcleanup.CreateMany: %w", repository.ErrInvalid)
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
		)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		if _, err := results.Exec(); err != nil {
			return repository.Errors.Translate("attachmentcleanup.CreateMany", err)
		}
	}

	return repository.Errors.Translate("attachmentcleanup.CreateMany", results.Close())
}
