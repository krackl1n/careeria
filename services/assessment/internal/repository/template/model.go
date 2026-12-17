package template

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
)

type row struct {
	ID                  uuid.UUID
	CompanyID           uuid.UUID
	Title               string
	LastRevisionOrdinal uint32
	Version             int64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CompanyID,
		&m.Title,
		&m.LastRevisionOrdinal,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)

	return m, err
}
