package revision

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID              uuid.UUID
	TemplateID      uuid.UUID
	Number          int
	Channel         string
	Locale          string
	SubjectTemplate pgtype.Text
	BodyTemplate    string
	Status          string
	Version         int64
	CreatedAt       time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.TemplateID,
		&m.Number,
		&m.Channel,
		&m.Locale,
		&m.SubjectTemplate,
		&m.BodyTemplate,
		&m.Status,
		&m.Version,
		&m.CreatedAt,
	)
	return m, err
}
