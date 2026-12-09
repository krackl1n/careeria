package resumecleanup

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, j *cleanup.Job) error {
	if j == nil {
		return fmt.Errorf("create cleanup job: %w", domain.ErrInvalid)
	}
	const query = `INSERT INTO public.resume_cleanup_jobs(id,version,resume_version_id,operation_id,upload_operation_id,file_id,reason,status,attempts,next_attempt_at,lease_token,lease_until,last_error,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`
	_, err := r.client.Executor(ctx).Exec(ctx, query, j.ID, j.Version, j.ResumeVersionID, j.OperationID, j.UploadOperationID, j.FileID, j.Reason, j.Status, j.Attempts, j.NextAttemptAt, j.LeaseToken, j.LeaseUntil, j.LastError, j.CreatedAt, j.UpdatedAt)
	return repository.Errors.Translate("create cleanup job", err)
}
