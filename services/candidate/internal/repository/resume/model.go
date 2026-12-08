package resume

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type row struct {
	ID              uuid.UUID
	CandidateID     uuid.UUID
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Title           string
	Language        string
	Lifecycle       string
	ActiveVersionID pgtype.UUID
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CandidateID,
		&m.Title,
		&m.Language,
		&m.Lifecycle,
		&m.ActiveVersionID,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, repository.Errors.Translate("scan resume", err)
}
