package sendoperation

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID               uuid.UUID
	ConversationID   uuid.UUID
	SenderID         uuid.UUID
	MessageID        uuid.UUID
	RequestHash      string
	Content          pgtype.Text
	ReplyToMessageID pgtype.UUID
	Status           string
	FailureCode      pgtype.Text
	MessageSequence  pgtype.Int8
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type childRow struct {
	AttachmentID       pgtype.UUID
	FileID             pgtype.UUID
	BindOperationID    pgtype.UUID
	ReleaseOperationID pgtype.UUID
	Status             pgtype.Text
	BindingID          pgtype.UUID
	FileName           pgtype.Text
	SizeBytes          pgtype.Int8
	MIMEType           pgtype.Text
	ConfirmedAt        pgtype.Timestamptz
}

func scan(source pgx.Row) (row, childRow, error) {
	var m row
	var c childRow
	err := source.Scan(
		&m.ID,
		&m.ConversationID,
		&m.SenderID,
		&m.MessageID,
		&m.RequestHash,
		&m.Content,
		&m.ReplyToMessageID,
		&m.Status,
		&m.FailureCode,
		&m.MessageSequence,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&c.AttachmentID,
		&c.FileID,
		&c.BindOperationID,
		&c.ReleaseOperationID,
		&c.Status,
		&c.BindingID,
		&c.FileName,
		&c.SizeBytes,
		&c.MIMEType,
		&c.ConfirmedAt,
	)
	return m, c, err
}
