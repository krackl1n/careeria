package attachmentcleanup

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                 uuid.UUID
	FileID             uuid.UUID
	MessageID          uuid.UUID
	BindingID          uuid.UUID
	BindOperationID    uuid.UUID
	ReleaseOperationID uuid.UUID
	Reason             string
	State              string
	Attempts           int
	NotBefore          time.Time
	NextAttemptAt      pgtype.Timestamptz
	LeaseToken         pgtype.UUID
	LeaseUntil         pgtype.Timestamptz
	LastErrorCode      pgtype.Text
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.FileID,
		&m.MessageID,
		&m.BindingID,
		&m.BindOperationID,
		&m.ReleaseOperationID,
		&m.Reason,
		&m.State,
		&m.Attempts,
		&m.NotBefore,
		&m.NextAttemptAt,
		&m.LeaseToken,
		&m.LeaseUntil,
		&m.LastErrorCode,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, err
}
