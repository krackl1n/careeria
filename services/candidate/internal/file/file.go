package file

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

const Purpose = "candidate_resume"

type UploadRequest struct {
	OperationID      uuid.UUID
	IdentityID       uuid.UUID
	CandidateID      uuid.UUID
	ResumeVersionID  uuid.UUID
	Purpose          string
	OriginalFilename string
	MaxBytes         int64
	AllowedMIMETypes []string
}

type UploadInstructions struct {
	URL       string
	Method    string
	Headers   map[string]string
	ExpiresAt time.Time
}

type Observation struct {
	Resolved        bool
	Exists          bool
	BindingVerified bool
	OperationID     uuid.UUID
	IdentityID      uuid.UUID
	CandidateID     uuid.UUID
	ResumeVersionID uuid.UUID
	FileID          uuid.UUID
	Purpose         string
	Status          resumeversion.Status
	Metadata        *resumeversion.Metadata
}

type BeginResult struct {
	Observation Observation
	Upload      *UploadInstructions
}

type ReleaseRequest struct {
	OperationID       uuid.UUID
	UploadOperationID uuid.UUID
	CandidateID       uuid.UUID
	ResumeVersionID   uuid.UUID
	FileID            *uuid.UUID
	Purpose           string
}

type DownloadRequest struct {
	ActorID         uuid.UUID
	CandidateID     uuid.UUID
	ResumeVersionID uuid.UUID
	FileID          uuid.UUID
	Purpose         string
	TTL             time.Duration
}

type Download struct {
	URL       string
	ExpiresAt time.Time
}
