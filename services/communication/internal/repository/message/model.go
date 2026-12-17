package message

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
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

type childRow struct {
	ID                 pgtype.UUID
	FileID             pgtype.UUID
	BindingID          pgtype.UUID
	BindOperationID    pgtype.UUID
	ReleaseOperationID pgtype.UUID
	FileName           pgtype.Text
	SizeBytes          pgtype.Int8
	MIMEType           pgtype.Text
	CreatedAt          pgtype.Timestamptz
}

func scan(source pgx.Row) (row, childRow, error) {
	var m row
	var c childRow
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
		&c.ID,
		&c.FileID,
		&c.BindingID,
		&c.BindOperationID,
		&c.ReleaseOperationID,
		&c.FileName,
		&c.SizeBytes,
		&c.MIMEType,
		&c.CreatedAt,
	)
	return m, c, err
}
