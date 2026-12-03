package skillset

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(&m.State.CandidateID, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt, &m.Collection)
	return m, pgutil.Error("scan skillset", err)
}
