package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/clock"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
	policy "github.com/krackl1n/careeria/services/candidate/internal/policy"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

type FileService interface {
	Download(context.Context, file.DownloadRequest) (file.Download, error)
}

type ProfileReader interface {
	GetOwn(context.Context, uuid.UUID) (view.OwnProfile, error)
	GetDiscoverable(context.Context, uuid.UUID) (view.Document, error)
	ScanDiscoverable(context.Context, int, *view.Cursor) (view.Page, error)
	ListResumes(context.Context, uuid.UUID, bool, int, *view.Cursor) (view.ResumePage, error)
	ListVersions(context.Context, uuid.UUID, int, *int32) (view.VersionPage, error)
}

type ProfileRepository interface {
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
	GetByIdentity(context.Context, uuid.UUID) (*profile.Profile, error)
}

type ResumeRepository interface {
	Get(context.Context, uuid.UUID) (*resume.Resume, error)
}

type VersionRepository interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
}

type Dependencies struct {
	Profiles   ProfileRepository
	Resumes    ResumeRepository
	Versions   VersionRepository
	Reader     ProfileReader
	Authorizer Authorizer
	Files      FileService
	Clock      clock.Clock
}

type Service struct {
	deps   Dependencies
	limits policy.Limits
}

func NewService(deps Dependencies, limits policy.Limits) (*Service, error) {
	if deps.Profiles == nil || deps.Resumes == nil || deps.Versions == nil || deps.Reader == nil || deps.Authorizer == nil || deps.Files == nil || deps.Clock == nil {
		return nil, domain.ErrInvalid
	}

	if err := limits.Validate(); err != nil {
		return nil, err
	}

	return &Service{
		deps:   deps,
		limits: limits,
	}, nil
}
