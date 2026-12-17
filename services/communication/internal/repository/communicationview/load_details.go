package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

func (r *PostgresRepository) loadDetails(ctx context.Context, conversationID, identityID uuid.UUID, items []readmodel.Message) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(items))
	index := make(map[uuid.UUID]int, len(items))
	for i, item := range items {
		ids[i] = item.Message.ID
		index[ids[i]] = i
	}

	if err := r.readAttachments(ctx, conversationID, identityID, ids, items, index); err != nil {
		return err
	}

	if err := r.readReactions(ctx, conversationID, identityID, ids, items, index); err != nil {
		return err
	}

	return r.readReplyCounts(ctx, conversationID, identityID, ids, items, index)
}
