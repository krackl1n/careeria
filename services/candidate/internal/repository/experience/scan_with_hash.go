package experience

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanWithHash(source pgx.Row, hash *string) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CandidateID,
		&m.CompanyName,
		&m.CompanyID,
		&m.Title,
		&m.Description,
		&m.StartedOn,
		&m.EndedOn,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		hash,
	)
	return m, pgutil.Error("scan experience request", err)
}
