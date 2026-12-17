package file

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.File, expected []int64) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("file.UpdateMany: %w", repository.ErrTransactionRequired)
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
			return fmt.Errorf("file.UpdateMany: %w", repository.ErrInvalid)
		}
		seen[entity.ID] = true
		var verifiedMIME, verifiedChecksum *string
		var verifiedSize *int64
		if entity.Verified != nil {
			verifiedMIME = &entity.Verified.MIMEType
			verifiedSize = &entity.Verified.SizeBytes
			verifiedChecksum = &entity.Verified.SHA256
		}
		batch.Queue(updateQuery, entity.ID,
			expected[i],
			entity.OwnerIdentityID,
			entity.Purpose,
			string(entity.State),
			entity.DeclaredFilename,
			entity.Declared.MIMEType,
			entity.Declared.SizeBytes,
			entity.Declared.SHA256,
			verifiedMIME,
			verifiedSize,
			verifiedChecksum,
			entity.StorageObjectKey,
			entity.StorageVersionID,
			entity.RejectionCode,
			entity.Version,
			entity.CreatedAt,
			entity.UpdatedAt,
			postgres.OptionalTime(entity.ReadyAt),
			postgres.OptionalTime(entity.DeletedAt))
	}
	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("file.UpdateMany", err)
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("save batch aggregate: %w", errorsdomain.ErrConflict)
		}
	}
	return repository.Errors.Translate("close file batch", results.Close())
}
