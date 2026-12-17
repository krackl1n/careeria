package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

func (r *PostgresRepository) ListMessages(ctx context.Context, conversationID, identityID uuid.UUID, before, after int64, limit int) (readmodel.MessagePage, error) {
	return r.listMessages(ctx, conversationID, identityID, before, after, limit, uuid.Nil)
}
