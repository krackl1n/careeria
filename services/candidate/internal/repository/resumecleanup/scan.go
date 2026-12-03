package resumecleanup

import (
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(row pgx.Row) (resumecleanup.Job, error) {
	var j resumecleanup.Job
	err := row.Scan(&j.ID, &j.ResumeVersionID, &j.OperationID, &j.UploadOperationID, &j.FileID, &j.Reason, &j.Status, &j.Attempts, &j.NextAttemptAt, &j.LeaseToken, &j.LeaseUntil, &j.LastError, &j.CreatedAt, &j.UpdatedAt)
	return j, pgutil.Error("scan resume cleanup", err)
}
