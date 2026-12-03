package file

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

const Purpose = "candidate_resume"

type UploadRequest struct {
	OperationID, IdentityID, CandidateID, ResumeVersionID uuid.UUID
	Purpose, OriginalFilename                             string
	MaxBytes                                              int64
	AllowedMIMETypes                                      []string
}
type UploadInstructions struct {
	URL, Method string
	Headers     map[string]string
	ExpiresAt   time.Time
}

// Observation is trusted File Service data. Resolved=false is an unknown outcome,
// never evidence that no file/binding exists. BindingVerified gates readiness.
type Observation struct {
	Resolved, Exists, BindingVerified                             bool
	OperationID, IdentityID, CandidateID, ResumeVersionID, FileID uuid.UUID
	Purpose                                                       string
	Status                                                        resumeversion.Status
	Metadata                                                      *resumeversion.Metadata
}
type BeginResult struct {
	Observation Observation
	Upload      *UploadInstructions
}
type ReleaseRequest struct {
	OperationID, UploadOperationID, CandidateID, ResumeVersionID uuid.UUID
	FileID                                                       *uuid.UUID
	Purpose                                                      string
}
type DownloadRequest struct {
	ActorID, CandidateID, ResumeVersionID, FileID uuid.UUID
	Purpose                                       string
	TTL                                           time.Duration
}
type Download struct {
	URL       string
	ExpiresAt time.Time
}
