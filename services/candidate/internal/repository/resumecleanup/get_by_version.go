package resumecleanup

import (
	"context"

	"github.com/google/uuid"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
)

func (r *PostgresRepository) GetByVersion(ctx context.Context, id uuid.UUID) (*cleanup.Job, error) {
	const query = `SELECT id,version,resume_version_id,operation_id,upload_operation_id,file_id,reason,status,attempts,next_attempt_at,lease_token,lease_until,last_error,created_at,updated_at FROM public.resume_cleanup_jobs WHERE resume_version_id=$1`
	return scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
}
