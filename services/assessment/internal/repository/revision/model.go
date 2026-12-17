package revision

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID               uuid.UUID
	TemplateID       uuid.UUID
	Ordinal          uint32
	AssessmentType   pgtype.Text
	ScoringKind      pgtype.Text
	AlgorithmVersion pgtype.Text
	AutomaticWeight  pgtype.Int4
	ManualWeight     pgtype.Int4
	TimeLimit        pgtype.Int4
	Threshold        pgtype.Int4
	Status           string
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	PublishedAt      pgtype.Timestamptz
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.TemplateID,
		&m.Ordinal,
		&m.AssessmentType,
		&m.ScoringKind,
		&m.AlgorithmVersion,
		&m.AutomaticWeight,
		&m.ManualWeight,
		&m.TimeLimit,
		&m.Threshold,
		&m.Status,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.PublishedAt,
	)

	return m, err
}
