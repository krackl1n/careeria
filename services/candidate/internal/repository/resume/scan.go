package resume

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(&m.State.ID, &m.State.CandidateID, &m.State.Title, &m.State.Language, &m.State.Lifecycle, &m.State.ActiveVersionID, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt)
	return m, pgutil.Error("scan resume", err)
}
