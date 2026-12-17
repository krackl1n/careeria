package outbox

import (
	"context"
	"time"

	"github.com/krackl1n/careeria/kafka"
	shared "github.com/krackl1n/careeria/outbox"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

type Relay struct {
	client     postgres.ExecutorProvider
	lease      time.Duration
	retryDelay time.Duration
}

func NewRelay(client postgres.ExecutorProvider, lease, retryDelay time.Duration) *Relay {
	return &Relay{client: client, lease: lease, retryDelay: retryDelay}
}

func (r *Relay) ClaimPending(ctx context.Context, limit int) ([]shared.Entry[kafka.EventEnvelope], error) {
	const query = `
 WITH claimed AS (
     SELECT id
     FROM public.outbox_messages
     WHERE (status IN ('PENDING','FAILED') AND (next_attempt_at IS NULL OR next_attempt_at <= now()))
        OR (status = 'PROCESSING' AND processing_started_at < now() - $2::interval)
     ORDER BY occurred_at, id
     FOR UPDATE SKIP LOCKED
     LIMIT $1
 )
 UPDATE public.outbox_messages AS o
 SET status = 'PROCESSING', attempts = attempts + 1,
     processing_started_at = now(), updated_at = now()
 FROM claimed
 WHERE o.id = claimed.id
 RETURNING o.id, o.event_id, o.aggregate_type, o.aggregate_id, o.aggregate_version,
           o.event_type, o.payload, o.headers, o.occurred_at, o.attempts::text`

	rows, err := r.client.Executor(ctx).Query(ctx, query, limit, r.lease)
	if err != nil {
		return nil, repository.Errors.Translate("claim company events", err)
	}
	defer rows.Close()

	entries := make([]shared.Entry[kafka.EventEnvelope], 0, limit)
	for rows.Next() {
		var entry shared.Entry[kafka.EventEnvelope]
		m := &entry.Message
		if err := rows.Scan(
			&m.MessageID, &m.EventID, &m.AggregateType, &m.AggregateID, &m.AggregateVersion,
			&m.EventType, &m.Payload, &m.Headers, &m.OccurredAt, &entry.ClaimToken,
		); err != nil {
			return nil, repository.Errors.Translate("scan company event", err)
		}
		entry.ID = m.MessageID.String()
		entries = append(entries, entry)
	}
	return entries, repository.Errors.Translate("read company events", rows.Err())
}
