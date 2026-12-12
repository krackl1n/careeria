package attempt

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                uuid.UUID
	JobID             uuid.UUID
	Ordinal           int
	LeaseToken        uuid.UUID
	Status            string
	ProviderMessageID pgtype.Text
	ErrorClass        pgtype.Text
	StartedAt         time.Time
	FinishedAt        pgtype.Timestamptz
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.JobID,
		&m.Ordinal,
		&m.LeaseToken,
		&m.Status,
		&m.ProviderMessageID,
		&m.ErrorClass,
		&m.StartedAt,
		&m.FinishedAt,
	)
	return m, err
}
