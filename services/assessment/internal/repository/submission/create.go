package submission

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Submission, requestID uuid.UUID, requestHash string) error {
	if err := repository.RequireTransaction(ctx, "submission.Create"); err != nil {
		return err
	}

	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("submission.Create: %w", repository.ErrInvalid)
	}

	if err := repository.ValidateCreation(requestID, requestHash); err != nil {
		return err
	}

	if entity.Status != domain.Pending {
		return fmt.Errorf("submission.Create: %w", repository.ErrInvalid)
	}

	const guardQuery = `
SELECT id FROM public.assessment_sessions
WHERE id=$1 AND status='IN_PROGRESS' AND clock_timestamp()<expires_at
FOR UPDATE
`

	var sessionID uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, guardQuery, entity.SessionID).Scan(&sessionID); err != nil {
		if postgres.ClassifyError(err) == postgres.ErrorNotFound {
			return fmt.Errorf("submission.Create session guard: %w", errorsdomain.ErrVersionConflict)
		}

		return repository.Errors.Translate("submission.Create session guard", err)
	}

	const query = `
INSERT INTO public.task_submissions (
    id,
    revision_id,
    session_id,
    task_id,
    language,
    source_code,
    status,
    runner_operation_id,
    version,
    created_at,
    updated_at,
    create_request_id,
    create_request_hash
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13
)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query,
		entity.ID,
		entity.RevisionID,
		entity.SessionID,
		entity.TaskID,
		entity.Language,
		entity.SourceCode,
		string(entity.Status),
		entity.RunnerOperationID,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		requestHash,
	)
	if err != nil {
		return repository.Errors.Translate("submission.Create", err)
	}

	return nil
}
