package inapp

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
)

type row struct {
	ID          uuid.UUID
	JobID       uuid.UUID
	RecipientID uuid.UUID
	Title       string
	Body        string
	CreatedAt   time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.JobID,
		&m.RecipientID,
		&m.Title,
		&m.Body,
		&m.CreatedAt,
	)
	return m, err
}
