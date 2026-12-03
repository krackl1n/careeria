package resumecleanup

import (
	"time"

	"github.com/google/uuid"
)

// UploadOperationID recovers a lost Begin response; OperationID identifies the
// independent idempotent release. File bytes and storage keys never live here.
type Job struct {
	ID, ResumeVersionID, OperationID, UploadOperationID uuid.UUID
	FileID                                              *uuid.UUID
	Reason, Status                                      string
	Attempts                                            int
	NextAttemptAt                                       *time.Time
	LeaseToken                                          *uuid.UUID
	LeaseUntil                                          *time.Time
	LastError                                           *string
	CreatedAt, UpdatedAt                                time.Time
}
