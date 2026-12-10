package application

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type row struct {
	ID          uuid.UUID
	VacancyID   uuid.UUID
	CandidateID uuid.UUID
	Stage       string
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.VacancyID,
		&m.CandidateID,
		&m.Stage,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, err
}
