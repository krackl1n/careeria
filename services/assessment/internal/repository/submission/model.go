package submission

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                uuid.UUID
	RevisionID        uuid.UUID
	SessionID         uuid.UUID
	TaskID            uuid.UUID
	Language          string
	SourceCode        string
	Status            string
	RunnerOperationID uuid.UUID
	ExecutionTime     pgtype.Int8
	PeakMemory        pgtype.Int8
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.RevisionID,
		&m.SessionID,
		&m.TaskID,
		&m.Language,
		&m.SourceCode,
		&m.Status,
		&m.RunnerOperationID,
		&m.ExecutionTime,
		&m.PeakMemory,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)

	return m, err
}
