package check

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) CreateMany(ctx context.Context, entities []*domain.Check) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("create checks: %w", repository.ErrTransactionRequired)
	}
	if len(entities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(entities))
	files := make([]uuid.UUID, len(entities))
	ops := make([]uuid.UUID, len(entities))
	types := make([]string, len(entities))
	objects := make([]string, len(entities))
	statuses := make([]string, len(entities))
	codes := make([]pgtype.Text, len(entities))
	created := make([]time.Time, len(entities))
	started := make([]pgtype.Timestamptz, len(entities))
	completed := make([]pgtype.Timestamptz, len(entities))
	for i, c := range entities {
		if c == nil {
			return fmt.Errorf("create checks: %w", repository.ErrInvalid)
		}
		ids[i] = c.ID
		files[i] = c.FileID
		ops[i] = c.OperationID
		types[i] = string(c.Type)
		objects[i] = c.ObjectVersionID
		statuses[i] = string(c.Status)
		codes[i] = pgtype.Text{String: c.ResultCode, Valid: c.ResultCode != ""}
		created[i] = c.CreatedAt
		started[i] = pgtype.Timestamptz{Time: c.StartedAt, Valid: !c.StartedAt.IsZero()}
		completed[i] = pgtype.Timestamptz{Time: c.CompletedAt, Valid: !c.CompletedAt.IsZero()}
	}
	const query = `
INSERT INTO public.file_checks (
    id,
    file_id,
    operation_id,
    check_type,
    storage_version_id,
    status,
    safe_result_code,
    created_at,
    started_at,
    completed_at
)
SELECT *
FROM UNNEST(
    $1::uuid[], $2::uuid[], $3::uuid[], $4::text[], $5::text[],
    $6::text[], $7::text[], $8::timestamptz[], $9::timestamptz[], $10::timestamptz[]
)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, ids, files, ops, types, objects, statuses, codes, created, started, completed)
	return repository.Errors.Translate("create checks", err)
}
