package resumeversion

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.ResumeID,
		&m.Ordinal,
		&m.OperationID,
		&m.RequestHash,
		&m.FileID,
		&m.Status,
		&m.OriginalFilename,
		&m.MIME,
		&m.Size,
		&m.Checksum,
		&m.ReadyAt,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, pgutil.Error("scan resumeversion", err)
}
