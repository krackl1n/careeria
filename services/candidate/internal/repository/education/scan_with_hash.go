package education

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanWithHash(source pgx.Row, hash *string) (row, error) {
	var m row
	err := source.Scan(&m.State.ID, &m.State.CandidateID, &m.State.Details.Institution, &m.State.Details.Program, &m.State.Details.Degree, &m.State.Details.FieldOfStudy, &m.Start, &m.End, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt, hash)
	return m, pgutil.Error("scan education request", err)
}
