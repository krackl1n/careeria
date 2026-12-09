package resumecleanup

import (
	"github.com/jackc/pgx/v5"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func scan(row pgx.Row) (*cleanup.Job, error) {
	var j cleanup.Job
	err := row.Scan(&j.ID, &j.Version, &j.ResumeVersionID, &j.OperationID, &j.UploadOperationID, &j.FileID, &j.Reason, &j.Status, &j.Attempts, &j.NextAttemptAt, &j.LeaseToken, &j.LeaseUntil, &j.LastError, &j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		return nil, repository.Errors.Translate("scan cleanup job", err)
	}
	return &j, nil
}
