package conversation

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) saveChildren(ctx context.Context, e *domain.Conversation) error {
	const query = `
INSERT INTO public.conversation_participants (
 conversation_id, identity_id, role, status, visible_from_sequence, joined_at, removed_at, archived_at, is_muted
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT (conversation_id,identity_id) DO UPDATE
SET status = EXCLUDED.status, removed_at = EXCLUDED.removed_at, archived_at = EXCLUDED.archived_at, is_muted = EXCLUDED.is_muted
WHERE conversation_participants.role = EXCLUDED.role
 AND conversation_participants.visible_from_sequence = EXCLUDED.visible_from_sequence
 AND conversation_participants.joined_at = EXCLUDED.joined_at
 AND (conversation_participants.status='ACTIVE' OR EXCLUDED.status='REMOVED')
`
	batch := &pgx.Batch{}
	for _, p := range e.Participants {
		batch.Queue(
			query,
			e.ID,
			p.IdentityID,
			string(p.Role),
			string(p.Status),
			p.VisibleFromSequence,
			p.JoinedAt,
			postgres.OptionalTime(p.RemovedAt),
			postgres.OptionalTime(p.ArchivedAt),
			p.IsMuted,
		)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range e.Participants {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("conversation.saveParticipants", err)
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("conversation.saveParticipants: %w", errorsdomain.ErrConflict)
		}
	}

	return repository.Errors.Translate("conversation.saveParticipants", results.Close())
}
