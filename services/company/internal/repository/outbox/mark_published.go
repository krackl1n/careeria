package outbox

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/kafka"
	shared "github.com/krackl1n/careeria/outbox"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *Relay) MarkPublished(ctx context.Context, entries []shared.Entry[kafka.EventEnvelope]) error {
	const query = `
 UPDATE public.outbox_messages AS o
 SET status='PUBLISHED', published_at=now(), updated_at=now(),
     processing_started_at=NULL, next_attempt_at=NULL, last_error=NULL
 FROM unnest($1::uuid[], $2::text[]) AS claimed(id, token)
 WHERE o.id=claimed.id AND o.status='PROCESSING' AND o.attempts::text=claimed.token`
	ids := make([]uuid.UUID, len(entries))
	tokens := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.Message.MessageID
		tokens[i] = entry.ClaimToken
	}
	_, err := r.client.Executor(ctx).Exec(ctx, query, ids, tokens)
	return repository.Errors.Translate("mark company events published", err)
}
