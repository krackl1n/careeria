package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Job, requestID uuid.UUID, hash string) error {
	if entity == nil || entity.Version != 1 || requestID == uuid.Nil || hash == "" {
		return fmt.Errorf("create notification: %w", repository.ErrInvalid)
	}
	payload, err := json.Marshal(entity.Parameters)
	if err != nil {
		return fmt.Errorf("encode notification parameters: %w", repository.ErrInvalid)
	}
	const query = `
INSERT INTO public.delivery_jobs (
    id,
    created_by,
    recipient_id,
    template_revision_id,
    template_payload,
    status,
    scheduled_at,
    version,
    created_at,
    updated_at,
    create_request_id,
    create_request_hash
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
`
	_, err = r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		postgres.OptionalUUID(entity.CreatedBy),
		entity.RecipientID,
		entity.RevisionID,
		payload,
		string(entity.Status),
		entity.ScheduledAt,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		hash,
	)
	return repository.Errors.Translate("create notification job", err)
}
