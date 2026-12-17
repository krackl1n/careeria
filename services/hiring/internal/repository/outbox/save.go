package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Save(ctx context.Context, message domain.Message) error {
	if message.ID == uuid.Nil || message.EventID == uuid.Nil || message.AggregateID == uuid.Nil || message.EventType == "" || message.AggregateType == "" || message.OccurredAt.IsZero() || !json.Valid(message.Payload) || (message.AggregateVersion != nil && *message.AggregateVersion < 1) {
		return fmt.Errorf("outbox.Save: %w", repository.ErrInvalid)
	}
	headers := message.Headers
	if headers == nil {
		headers = map[string]any{}
	}
	raw, err := json.Marshal(headers)
	if err != nil {
		return fmt.Errorf("outbox.Save headers: %w", repository.ErrInvalid)
	}
	const query = `
INSERT INTO public.outbox_messages (
 id,event_id,aggregate_type,aggregate_id,aggregate_version,event_type,payload,headers,partition_key,status,occurred_at,created_at,updated_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'PENDING',$10,$10,$10)
`
	_, err = r.client.Executor(ctx).Exec(
		ctx,
		query,
		message.ID,
		message.EventID,
		string(message.AggregateType),
		message.AggregateID,
		message.AggregateVersion,
		string(message.EventType),
		message.Payload,
		raw,
		message.PartitionKey,
		message.OccurredAt,
	)
	mapping := postgres.ErrorMapping{
		AlreadyExists: repository.ErrAlreadyExists,
		Invalid:       repository.ErrInvalid,
		Canceled:      context.Canceled,
		Deadline:      context.DeadlineExceeded,
		Unavailable:   repository.ErrUnavailable,
	}
	return mapping.Translate("outbox.Save", err)
}
