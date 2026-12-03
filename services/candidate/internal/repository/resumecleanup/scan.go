package resumecleanup

import (
	"github.com/jackc/pgx/v5"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(row pgx.Row) (view.CleanupJob, error) {
	var j view.CleanupJob
	err := row.Scan(
		&j.ID,
		&j.ResumeVersionID,
		&j.OperationID,
		&j.UploadOperationID,
		&j.FileID,
		&j.Reason,
		&j.Status,
		&j.Attempts,
		&j.NextAttemptAt,
		&j.LeaseToken,
		&j.LeaseUntil,
		&j.LastError,
		&j.CreatedAt,
		&j.UpdatedAt,
	)
	return j, pgutil.Error("scan resume cleanup", err)
}
