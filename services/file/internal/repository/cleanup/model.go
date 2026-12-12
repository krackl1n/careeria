package cleanup

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID            uuid.UUID
	FileID        uuid.UUID
	OperationID   uuid.UUID
	Reason        string
	State         string
	Attempts      int
	NotBefore     time.Time
	NextAttemptAt pgtype.Timestamptz
	LeaseToken    pgtype.UUID
	LeaseUntil    pgtype.Timestamptz
	LastErrorCode pgtype.Text
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.FileID,
		&m.OperationID,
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
