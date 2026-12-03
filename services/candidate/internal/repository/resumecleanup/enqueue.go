package resumecleanup

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
	"github.com/krackl1n/careeria/txmanager"
)

const enqueueQuery = `
INSERT INTO public.resume_cleanup_jobs(id, resume_version_id, operation_id, file_id, reason, status, created_at, updated_at)
VALUES($1,$2,$3,$4,$5,'PENDING',$6,$6) ON CONFLICT(resume_version_id) DO
UPDATE
SET file_id = COALESCE(resume_cleanup_jobs.file_id, EXCLUDED.file_id),
    status = CASE
                 WHEN resume_cleanup_jobs.status = 'DONE' THEN 'PENDING'
                 ELSE resume_cleanup_jobs.status
             END,
             updated_at = EXCLUDED.updated_at
WHERE resume_cleanup_jobs.operation_id = EXCLUDED.operation_id
    AND (resume_cleanup_jobs.file_id IS NULL
         OR EXCLUDED.file_id IS NULL
         OR resume_cleanup_jobs.file_id = EXCLUDED.file_id)
`

func (r *PostgresRepository) Enqueue(ctx context.Context, j view.CleanupJob) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return domain.ErrTransactionRequired
	}

	if j.ID == uuid.Nil || j.ResumeVersionID == uuid.Nil || j.OperationID == uuid.Nil || strings.TrimSpace(j.Reason) == "" || j.CreatedAt.IsZero() || (j.FileID != nil && *j.FileID == uuid.Nil) {
		return domain.ErrInvalid
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, enqueueQuery, j.ID, j.ResumeVersionID, j.OperationID, j.FileID, j.Reason, j.CreatedAt)
	if err != nil {
		return pgutil.Error("enqueue resume cleanup", err)
	}

	if tag.RowsAffected() != 1 {
		return domain.ErrConflict
	}

	return nil
}
