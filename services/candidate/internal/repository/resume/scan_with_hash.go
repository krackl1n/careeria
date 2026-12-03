package resume

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanWithHash(source pgx.Row, hash *string) (row, error) {
	var m row
	err := source.Scan(&m.State.ID, &m.State.CandidateID, &m.State.Title, &m.State.Language, &m.State.Lifecycle, &m.State.ActiveVersionID, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt, hash)
	return m, pgutil.Error("scan resume request", err)
}
