package job

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/notification/internal/domain"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, e *domain.Job, expected int64) error {
	if e == nil || expected < 1 || e.Version <= expected {
		return fmt.Errorf("save notification job: %w", repository.ErrInvalid)
	}
	var subject, body *string
	if e.Rendered != nil {
		subject = &e.Rendered.Subject
		body = &e.Rendered.Body
	}
	const query = `
UPDATE public.delivery_jobs
SET
    rendered_subject = $3,
    rendered_body = $4,
    status = $5,
    next_attempt_at = $6,
    attempt_count = $7,
    lease_token = $8,
    lease_until = $9,
    version = $10,
    updated_at = $11
WHERE id = $1
    AND version = $2
`
	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		e.ID,
		expected,
		subject,
		body,
		string(e.Status),
		postgres.OptionalTime(e.NextAttemptAt),
		e.AttemptCount,
		postgres.OptionalUUID(e.LeaseToken),
		postgres.OptionalTime(e.LeaseUntil),
		e.Version,
		e.UpdatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("save notification job", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("save notification job: %w", errorsdomain.ErrConflict)
	}
	return nil
}
