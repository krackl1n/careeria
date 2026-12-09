package outbox

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	event "github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Create(ctx context.Context, m event.Message) error {
	const createQuery = `
INSERT INTO public.outbox_messages(id, event_id, aggregate_type, aggregate_id, aggregate_version, event_type, payload, headers, partition_key, status, occurred_at, created_at, updated_at)
VALUES($1,$2,$3,$4,$5,$6,$7,'{}'::JSONB,$4::UUID::text,'PENDING',$8,$8,$8)
`

	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return apperr.Wrap("outbox.Create", domain.ErrTransactionRequired)
	}

	if m.ID == uuid.Nil || m.EventID == uuid.Nil || m.AggregateID == uuid.Nil || m.AggregateVersion < 1 || m.AggregateType == "" || m.EventType == "" || m.OccurredAt.IsZero() || !json.Valid(m.Payload) {
		return apperr.Wrap("outbox.Create", domain.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, m.ID, m.EventID, m.AggregateType, m.AggregateID, m.AggregateVersion, m.EventType, m.Payload, m.OccurredAt)
	return repository.Errors.Translate("create candidate outbox event", err)
}
