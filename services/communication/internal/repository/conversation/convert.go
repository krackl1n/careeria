package conversation

import (
	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/directpair"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
)

func toDomain(m row) *domain.Conversation {
	e := &domain.Conversation{
		ID:           m.ID,
		Type:         domain.Type(m.Type),
		ContextID:    uuid.UUID(m.ContextID.Bytes),
		Status:       domain.Status(m.Status),
		NextSequence: m.NextSequence,
		Version:      m.Version,
		CreatedAt:    m.CreatedAt.UTC(),
		UpdatedAt:    m.UpdatedAt.UTC(),
	}

	if m.Low.Valid && m.High.Valid {
		e.DirectPair = &directpair.Pair{Low: uuid.UUID(m.Low.Bytes), High: uuid.UUID(m.High.Bytes)}
	}

	return e
}

func appendChild(e *domain.Conversation, c childRow) {
	if !c.IdentityID.Valid {
		return
	}

	e.Participants = append(
		e.Participants,
		participant.Participant{
			ConversationID:      e.ID,
			IdentityID:          uuid.UUID(c.IdentityID.Bytes),
			Role:                participant.Role(c.Role.String),
			Status:              participant.Status(c.Status.String),
			VisibleFromSequence: c.VisibleFromSequence.Int64,
			JoinedAt:            c.JoinedAt.Time.UTC(),
			RemovedAt:           c.RemovedAt.Time.UTC(),
			ArchivedAt:          c.ArchivedAt.Time.UTC(),
			IsMuted:             c.IsMuted.Bool,
		},
	)
}
