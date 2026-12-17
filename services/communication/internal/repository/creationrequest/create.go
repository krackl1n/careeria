package creationrequest

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
	"time"
)

func (r *PostgresRepository) Create(ctx context.Context, requestID, conversationID uuid.UUID, hash string, now time.Time) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("creationrequest.Create: %w", repository.ErrTransactionRequired)
	}
	const query = `INSERT INTO public.conversation_creation_requests(request_id,conversation_id,request_hash,created_at) VALUES($1,$2,$3,$4)`
	_, err := r.client.Executor(ctx).Exec(ctx, query, requestID, conversationID, hash, now)
	return repository.Errors.Translate("creationrequest.Create", err)
}
