package quarantine

import (
	"context"
	"time"

	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, consumer, topic string, partition int32, offset int64, hash, reason string, now time.Time) error {
	const query = `
INSERT INTO public.notification_quarantine (
    consumer, topic, partition, message_offset, source_hash, error_class, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (consumer, topic, partition, message_offset) DO NOTHING
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, consumer, topic, partition, offset, hash, reason, now)
	return repository.Errors.Translate("quarantine notification event", err)
}
