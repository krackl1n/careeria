package job

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID            uuid.UUID
	CreatedBy     pgtype.UUID
	RecipientID   uuid.UUID
	RevisionID    uuid.UUID
	Parameters    []byte
	Subject       pgtype.Text
	Body          pgtype.Text
	Status        string
	ScheduledAt   time.Time
	NextAttemptAt pgtype.Timestamptz
	AttemptCount  int
	LeaseToken    pgtype.UUID
	LeaseUntil    pgtype.Timestamptz
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CreatedBy,
		&m.RecipientID,
		&m.RevisionID,
		&m.Parameters,
		&m.Subject,
		&m.Body,
		&m.Status,
		&m.ScheduledAt,
		&m.NextAttemptAt,
		&m.AttemptCount,
		&m.LeaseToken,
		&m.LeaseUntil,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, err
}
