package communicationview

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	messagedomain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

type messageRow struct {
	ID               uuid.UUID
	ConversationID   uuid.UUID
	Sequence         int64
	SenderID         uuid.UUID
	ReplyToMessageID pgtype.UUID
	Content          pgtype.Text
	Status           string
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	EditedAt         pgtype.Timestamptz
	DeletedAt        pgtype.Timestamptz
}

func scanMessage(source pgx.Row) (messageRow, error) {
	var m messageRow
	err := source.Scan(
		&m.ID,
		&m.ConversationID,
		&m.Sequence,
		&m.SenderID,
		&m.ReplyToMessageID,
		&m.Content,
		&m.Status,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.EditedAt,
		&m.DeletedAt,
	)
	return m, err
}

func toMessage(m messageRow) *messagedomain.Message {
	return &messagedomain.Message{
		ID:               m.ID,
		ConversationID:   m.ConversationID,
		Sequence:         m.Sequence,
		SenderID:         m.SenderID,
		ReplyToMessageID: uuid.UUID(m.ReplyToMessageID.Bytes),
		Content:          m.Content.String,
		Status:           messagedomain.Status(m.Status),
		Version:          m.Version,
		CreatedAt:        m.CreatedAt.UTC(),
		UpdatedAt:        m.UpdatedAt.UTC(),
		EditedAt:         m.EditedAt.Time.UTC(),
		DeletedAt:        m.DeletedAt.Time.UTC(),
	}
}
