package resumecleanup

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) CreateBatch(ctx context.Context, jobs []*cleanup.Job) error {
	if len(jobs) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(jobs))
	versions := make([]uuid.UUID, len(jobs))
	operations := make([]uuid.UUID, len(jobs))
	uploads := make([]uuid.UUID, len(jobs))
	files := make([]pgtype.UUID, len(jobs))
	reasons := make([]string, len(jobs))
	created := make([]time.Time, len(jobs))
	for i, j := range jobs {
		ids[i] = j.ID
		versions[i] = j.ResumeVersionID
		operations[i] = j.OperationID
		uploads[i] = j.UploadOperationID
		reasons[i] = j.Reason
		created[i] = j.CreatedAt
		if j.FileID != nil {
			files[i] = pgtype.UUID{
				Bytes: [16]byte(*j.FileID),
				Valid: true,
			}
		}
	}
	const query = `
INSERT INTO public.resume_cleanup_jobs
    (id, version, resume_version_id, operation_id, upload_operation_id,
     file_id, reason, status, attempts, created_at, updated_at)
SELECT id, 1, version_id, operation_id, upload_id,
       file_id, reason, 'PENDING', 0, created_at, created_at
FROM UNNEST($1::uuid[], $2::uuid[], $3::uuid[], $4::uuid[],
            $5::uuid[], $6::text[], $7::timestamptz[])
    AS j(id, version_id, operation_id, upload_id, file_id, reason, created_at)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, ids, versions, operations, uploads, files, reasons, created)
	return repository.Errors.Translate("create cleanup batch", err)
}
