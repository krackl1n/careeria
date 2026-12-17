package cleanup

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) CreateMany(ctx context.Context, entities []*domain.Job) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("cleanup.CreateMany: %w", repository.ErrTransactionRequired)
	}

	if len(entities) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	seen := make(map[uuid.UUID]bool, len(entities))
	for _, entity := range entities {
		if entity == nil || entity.Version != 1 || seen[entity.ID] {
			return fmt.Errorf("cleanup.CreateMany: %w", repository.ErrInvalid)
		}
		seen[entity.ID] = true

		batch.Queue(createQuery, entity.ID,
			entity.FileID,
			entity.OperationID,
			entity.Reason,
			string(entity.State),
			entity.Attempts,
			entity.NotBefore,
			postgres.OptionalTime(entity.NextAttemptAt),
			postgres.OptionalUUID(entity.LeaseToken),
			postgres.OptionalTime(entity.LeaseUntil),
			entity.LastErrorCode,
			entity.Version,
			entity.CreatedAt,
			entity.UpdatedAt)
	}
	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("cleanup.CreateMany", err)
		}
		_ = tag
	}
	return repository.Errors.Translate("close cleanup batch", results.Close())
}
