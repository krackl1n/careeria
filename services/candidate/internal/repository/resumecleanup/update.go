package resumecleanup

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, j *cleanup.Job, expected int64) error {
	if j == nil || expected < 1 {
		return fmt.Errorf("update cleanup job: %w", domain.ErrInvalid)
	}
	const query = `UPDATE public.resume_cleanup_jobs SET version=$2,file_id=$6,status=$8,attempts=$9,next_attempt_at=$10,lease_token=$11,lease_until=$12,last_error=$13,updated_at=$15 WHERE id=$1 AND version=$16 AND resume_version_id=$3 AND operation_id=$4 AND upload_operation_id=$5 AND reason=$7 AND created_at=$14`
	tag, err := r.client.Executor(ctx).Exec(ctx, query, j.ID, j.Version, j.ResumeVersionID, j.OperationID, j.UploadOperationID, j.FileID, j.Reason, j.Status, j.Attempts, j.NextAttemptAt, j.LeaseToken, j.LeaseUntil, j.LastError, j.CreatedAt, j.UpdatedAt, expected)
	if err != nil {
		return repository.Errors.Translate("update cleanup job", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("update cleanup job: %w", domain.ErrConflict)
	}
	return nil
}
