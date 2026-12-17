package readreceipt

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
)

type row struct {
	ConversationID   uuid.UUID
	IdentityID       uuid.UUID
	LastReadSequence pgtype.Int8
	UpdatedAt        time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(&m.ConversationID, &m.IdentityID, &m.LastReadSequence, &m.UpdatedAt)
	return m, err
}

func toDomain(m row) *domain.ReadReceipt {
	return &domain.ReadReceipt{
		ConversationID:   m.ConversationID,
		IdentityID:       m.IdentityID,
		LastReadSequence: m.LastReadSequence.Int64,
		UpdatedAt:        m.UpdatedAt.UTC(),
	}
}
