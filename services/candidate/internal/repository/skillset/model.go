package skillset

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type row struct {
	CandidateID  uuid.UUID
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Keys         []string
	DisplayNames []string
	Levels       []string
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.CandidateID,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.Keys,
		&m.DisplayNames,
		&m.Levels,
	)
	return m, repository.Errors.Translate("scan skillset", err)
}
