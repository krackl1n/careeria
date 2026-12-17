package check

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID              uuid.UUID
	FileID          uuid.UUID
	OperationID     uuid.UUID
	Type            string
	ObjectVersionID string
	Status          string
	ResultCode      pgtype.Text
	CreatedAt       time.Time
	StartedAt       pgtype.Timestamptz
	CompletedAt     pgtype.Timestamptz
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.FileID,
		&m.OperationID,
		&m.Type,
		&m.ObjectVersionID,
		&m.Status,
		&m.ResultCode,
		&m.CreatedAt,
		&m.StartedAt,
		&m.CompletedAt,
	)
	return m, err
}
