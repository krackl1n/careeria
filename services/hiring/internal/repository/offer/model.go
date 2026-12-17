package offer

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type row struct {
	ID            uuid.UUID
	ApplicationID uuid.UUID
	Compensation  int64
	Currency      string
	Grade         string
	Status        string
	ExpiresAt     time.Time
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.ApplicationID,
		&m.Compensation,
		&m.Currency,
		&m.Grade,
		&m.Status,
		&m.ExpiresAt,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, err
}
