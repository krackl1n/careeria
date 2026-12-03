package experience

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanWithHash(source pgx.Row, hash *string) (row, error) {
	var m row
	err := source.Scan(&m.State.ID, &m.State.CandidateID, &m.State.Details.CompanyName, &m.State.Details.CompanyID, &m.State.Details.Title, &m.State.Details.Description, &m.Start, &m.End, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt, hash)
	return m, pgutil.Error("scan experience request", err)
}
