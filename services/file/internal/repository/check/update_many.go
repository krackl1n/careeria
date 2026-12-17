package check

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Check, expected []domain.Status) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("update checks: %w", repository.ErrTransactionRequired)
	}
	if len(entities) != len(expected) {
		return repository.ErrInvalid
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
	old := make([]string, len(entities))
	codes := make([]pgtype.Text, len(entities))
	created := make([]time.Time, len(entities))
	started := make([]pgtype.Timestamptz, len(entities))
	completed := make([]pgtype.Timestamptz, len(entities))
	seen := map[uuid.UUID]bool{}
	for i, c := range entities {
		if c == nil || seen[c.ID] {
			return repository.ErrInvalid
		}
		seen[c.ID] = true
		ids[i] = c.ID
		files[i] = c.FileID
		ops[i] = c.OperationID
		types[i] = string(c.Type)
		objects[i] = c.ObjectVersionID
		statuses[i] = string(c.Status)
		old[i] = string(expected[i])
		codes[i] = pgtype.Text{String: c.ResultCode, Valid: c.ResultCode != ""}
		created[i] = c.CreatedAt
		started[i] = pgtype.Timestamptz{Time: c.StartedAt, Valid: !c.StartedAt.IsZero()}
		completed[i] = pgtype.Timestamptz{Time: c.CompletedAt, Valid: !c.CompletedAt.IsZero()}
	}
	const query = `
WITH updated AS (
    UPDATE public.file_checks c
    SET status = i.status,
        safe_result_code = i.code,
        started_at = i.started,
        completed_at = i.completed
    FROM UNNEST(
        $1::uuid[], $2::uuid[], $3::uuid[], $4::text[], $5::text[], $6::text[],
        $7::text[], $8::timestamptz[], $9::timestamptz[], $10::timestamptz[], $11::text[]
    ) AS i(id, file_id, operation_id, kind, object, status, code, created, started, completed, expected)
    WHERE c.id = i.id AND c.status = i.expected AND c.status IN ('PENDING','RUNNING')
        AND c.file_id = i.file_id
        AND c.operation_id = i.operation_id
        AND c.check_type = i.kind
        AND c.storage_version_id = i.object
        AND c.created_at = i.created
        AND (c.started_at IS NULL OR c.started_at = i.started)
    RETURNING c.id
)
SELECT count(*) FROM updated
`
	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, ids, files, ops, types, objects, statuses, codes, created, started, completed, old).Scan(&count)
	if err != nil {
		return repository.Errors.Translate("update checks", err)
	}
	if count != len(entities) {
		return fmt.Errorf("update checks: %w", errorsdomain.ErrConflict)
	}
	return nil
}
