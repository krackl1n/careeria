package resumepreference

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type row struct {
	CandidateID     uuid.UUID
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	PrimaryResumeID pgtype.UUID
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.CandidateID,
		&m.PrimaryResumeID,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, repository.Errors.Translate("scan resumepreference", err)
}
