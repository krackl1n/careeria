package cleanup

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) SaveResults(ctx context.Context, entities []*domain.Job, expected []int64, tokens []uuid.UUID) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("cleanup.SaveResults: %w", repository.ErrTransactionRequired)
	}
	if len(entities) != len(expected) {
		return fmt.Errorf("batch versions: %w", repository.ErrInvalid)
	}
	if len(entities) != len(tokens) {
		return fmt.Errorf("batch tokens: %w", repository.ErrInvalid)
	}

	if len(entities) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	seen := make(map[uuid.UUID]bool, len(entities))
	for i, entity := range entities {
		_ = i
		if entity == nil || expected[i] < 1 || entity.Version <= expected[i] || tokens[i] == uuid.Nil || seen[entity.ID] {
			return fmt.Errorf("cleanup.SaveResults: %w", repository.ErrInvalid)
		}
		seen[entity.ID] = true

		batch.Queue(saveLeasedQuery, entity.ID,
			expected[i],
			tokens[i],
			string(entity.State),
			postgres.OptionalTime(entity.NextAttemptAt),
			postgres.OptionalUUID(entity.LeaseToken),
			postgres.OptionalTime(entity.LeaseUntil),
			entity.LastErrorCode,
			entity.Version,
			entity.UpdatedAt,
			entity.FileID,
			entity.OperationID,
			entity.Reason,
			entity.Attempts,
			entity.NotBefore,
			entity.CreatedAt)
	}
	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("cleanup.SaveResults", err)
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("save batch aggregate: %w", errorsdomain.ErrLeaseLost)
		}
	}
	return repository.Errors.Translate("close cleanup batch", results.Close())
}
