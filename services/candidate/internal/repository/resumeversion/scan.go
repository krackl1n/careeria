package resumeversion

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(&m.State.ID, &m.State.ResumeID, &m.State.Ordinal, &m.State.OperationID, &m.State.RequestHash, &m.State.FileID, &m.State.Status, &m.State.OriginalFilename, &m.MIME, &m.Size, &m.Checksum, &m.State.ReadyAt, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt)
	return m, pgutil.Error("scan resumeversion", err)
}
