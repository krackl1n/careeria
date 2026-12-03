package dto

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

type BeginResumeUpload struct {
	Target
	OperationID      uuid.UUID
	Title            string
	Language         string
	OriginalFilename string
}

type BeginVersionUpload struct {
	Target
	ResumeID         uuid.UUID
	OperationID      uuid.UUID
	ExpectedVersion  int64
	OriginalFilename string
}

type CompleteUpload struct {
	Target
	VersionID       uuid.UUID
	ExpectedVersion int64
}

type CancelUpload struct {
	ActorID         uuid.UUID
	CandidateID     uuid.UUID
	VersionID       uuid.UUID
	ExpectedVersion int64
}

type RenameResume struct {
	Target
	ResumeID        uuid.UUID
	ExpectedVersion int64
	Title           string
}

type ActivateVersion struct {
	Target
	ResumeID                uuid.UUID
	VersionID               uuid.UUID
	ExpectedVersion         int64
	ExpectedDocumentVersion int64
}

type SetPrimaryResume struct {
	Target
	ResumeID                *uuid.UUID
	ExpectedVersion         int64
	ExpectedResumeVersion   int64
	ExpectedDocumentVersion int64
}

type DeleteResume struct {
	Target
	ResumeID                  uuid.UUID
	ExpectedVersion           int64
	ExpectedPreferenceVersion int64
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
