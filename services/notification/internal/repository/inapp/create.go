package inapp

import (
	"context"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Notification) error {
	if e == nil {
		return repository.ErrInvalid
	}
	const query = `
INSERT INTO public.in_app_notifications (
    id, delivery_job_id, recipient_id, title, body, created_at
)
VALUES ($1, $2, $3, $4, $5, $6)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, e.ID, e.JobID, e.RecipientID, e.Title, e.Body, e.CreatedAt)
	return repository.Errors.Translate("create inbox notification", err)
}
