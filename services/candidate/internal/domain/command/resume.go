package command

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type BeginResumeUpload struct {
	Target
	OperationID                       uuid.UUID
	Title, Language, OriginalFilename string
}
type BeginVersionUpload struct {
	Target
	ResumeID, OperationID uuid.UUID
	ExpectedVersion       int64
	OriginalFilename      string
}
type CompleteUpload struct {
	Target
	VersionID       uuid.UUID
	ExpectedVersion int64
}
type CancelUpload struct {
	ActorID, CandidateID, VersionID uuid.UUID
	ExpectedVersion                 int64
}
type RenameResume struct {
	Target
	ResumeID        uuid.UUID
	ExpectedVersion int64
	Title           string
}
type ActivateVersion struct {
	Target
	ResumeID, VersionID                      uuid.UUID
	ExpectedVersion, ExpectedDocumentVersion int64
}
type SetPrimaryResume struct {
	Target
	ResumeID                                                        *uuid.UUID
	ExpectedVersion, ExpectedResumeVersion, ExpectedDocumentVersion int64
}
type DeleteResume struct {
	Target
	ResumeID                                   uuid.UUID
	ExpectedVersion, ExpectedPreferenceVersion int64
}
type UploadResult struct {
	Resume         *resume.Resume
	Version        *resumeversion.Version
	Upload         *file.UploadInstructions
	ProfileVersion int64
}
type ResumeResult struct {
	Resume         *resume.Resume
	ProfileVersion int64
}
type PrimaryResult struct {
	Preference     *resumepreference.Preference
	ProfileVersion int64
}
type DeleteResult struct {
	Resume         *resume.Resume
	Preference     *resumepreference.Preference
	ProfileVersion int64
}
