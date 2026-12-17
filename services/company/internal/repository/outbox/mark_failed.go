package outbox

import (
	"context"

	"github.com/krackl1n/careeria/kafka"
	shared "github.com/krackl1n/careeria/outbox"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *Relay) MarkFailed(ctx context.Context, entry shared.Entry[kafka.EventEnvelope], _ error) error {
	const query = `
 UPDATE public.outbox_messages
 SET status='FAILED', updated_at=now(), processing_started_at=NULL,
     next_attempt_at=now()+$3::interval, last_error='KAFKA_PUBLISH_FAILED'
 WHERE id=$1 AND status='PROCESSING' AND attempts::text=$2`

	_, err := r.client.Executor(ctx).Exec(ctx, query, entry.Message.MessageID, entry.ClaimToken, r.retryDelay)
	return repository.Errors.Translate("mark company event failed", err)
}
