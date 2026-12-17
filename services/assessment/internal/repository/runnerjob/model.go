package runnerjob

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	SubmissionID      uuid.UUID
	RunnerOperationID uuid.UUID
	Status            string
	Attempts          int
	NextAttemptAt     pgtype.Timestamptz
	LeaseToken        pgtype.UUID
	LeaseUntil        pgtype.Timestamptz
	LastErrorCode     string
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.SubmissionID,
		&m.RunnerOperationID,
		&m.Status,
		&m.Attempts,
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
