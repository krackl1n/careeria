package candidateview

import (
	"time"

	"github.com/google/uuid"
)

type CleanupJob struct {
	ID                uuid.UUID
	ResumeVersionID   uuid.UUID
	OperationID       uuid.UUID
	UploadOperationID uuid.UUID
	FileID            *uuid.UUID
	Reason            string
	Status            string
	Attempts          int
	NextAttemptAt     *time.Time
	LeaseToken        *uuid.UUID
	LeaseUntil        *time.Time
	LastError         *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
