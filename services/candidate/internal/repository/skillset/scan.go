package skillset

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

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
	return m, pgutil.Error("scan skillset", err)
}
