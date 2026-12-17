package job

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) CreateMany(ctx context.Context, entities []*domain.Job) error {
	if len(entities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(entities))
	creators := make([]pgtype.UUID, len(entities))
	recipients := make([]uuid.UUID, len(entities))
	revisions := make([]uuid.UUID, len(entities))
	payloads := make([][]byte, len(entities))
	scheduled := make([]time.Time, len(entities))
	created := make([]time.Time, len(entities))
	for i, e := range entities {
		if e == nil || e.Version != 1 {
			return fmt.Errorf("create notification batch: %w", repository.ErrInvalid)
		}
		raw, err := json.Marshal(e.Parameters)
		if err != nil {
			return fmt.Errorf("encode notification batch: %w", repository.ErrInvalid)
		}
		ids[i] = e.ID
		creators[i] = pgtype.UUID{Bytes: e.CreatedBy, Valid: e.CreatedBy != uuid.Nil}
		recipients[i] = e.RecipientID
		revisions[i] = e.RevisionID
		payloads[i] = raw
		scheduled[i] = e.ScheduledAt
		created[i] = e.CreatedAt
	}
	const query = `
INSERT INTO public.delivery_jobs (
    id, created_by, recipient_id, template_revision_id, template_payload,
    status, scheduled_at, version, created_at, updated_at
)
SELECT
    input.id,
    input.creator,
    input.recipient,
    input.revision,
    input.payload,
    'PENDING',
    input.scheduled,
    1,
    input.created,
    input.created
FROM UNNEST(
    $1::uuid[], $2::uuid[], $3::uuid[], $4::uuid[],
    $5::jsonb[], $6::timestamptz[], $7::timestamptz[]
) AS input(id, creator, recipient, revision, payload, scheduled, created)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, ids, creators, recipients, revisions, payloads, scheduled, created)
	return repository.Errors.Translate("create notification batch", err)
}
