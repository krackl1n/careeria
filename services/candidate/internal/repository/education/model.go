package education

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type row struct {
	ID           uuid.UUID
	CandidateID  uuid.UUID
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Institution  string
	Program      string
	Degree       string
	FieldOfStudy string
	StartedOn    pgtype.Date
	EndedOn      pgtype.Date
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CandidateID,
		&m.Institution,
		&m.Program,
		&m.Degree,
		&m.FieldOfStudy,
		&m.StartedOn,
		&m.EndedOn,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, repository.Errors.Translate("scan education", err)
}
