package binding

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Binding, expected []int64) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("binding.UpdateMany: %w", repository.ErrTransactionRequired)
	}
	if len(entities) != len(expected) {
		return fmt.Errorf("batch versions: %w", repository.ErrInvalid)
	}

	if len(entities) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	seen := make(map[uuid.UUID]bool, len(entities))
	for i, entity := range entities {
		if entity == nil || expected[i] < 1 || entity.Version <= expected[i] || seen[entity.ID] {
			return fmt.Errorf("binding.UpdateMany: %w", repository.ErrInvalid)
		}
		seen[entity.ID] = true

		batch.Queue(updateQuery, entity.ID,
			expected[i],
			entity.FileID,
			entity.OwnerService,
			entity.ResourceType,
			entity.ResourceID,
			entity.BindOperationID,
			postgres.OptionalUUID(entity.ReleaseOperationID),
			string(entity.Status),
			entity.Version,
			entity.CreatedAt,
			entity.UpdatedAt,
			postgres.OptionalTime(entity.ReleasedAt))
	}
	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("binding.UpdateMany", err)
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("save batch aggregate: %w", errorsdomain.ErrConflict)
		}
	}
	return repository.Errors.Translate("close binding batch", results.Close())
}
