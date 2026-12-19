package candidatequery

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type FileService interface {
	Download(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (file.Download, error)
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

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type SubmissionAccess interface {
	CheckSubmission(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) error
}

type Dependencies struct {
	Submissions  SubmissionAccess
	Transactions TransactionManager
	Profiles     ProfileRepository
	Resumes      ResumeRepository
	Versions     VersionRepository
	Reader       ProfileReader
	Access       Access
	Files        FileService
}

type Service struct {
	deps Dependencies
}

func NewService(deps Dependencies) (*Service, error) {
	if deps.Transactions == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: Transactions is required", domain.ErrInvalid)
	}
	if deps.Profiles == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: Profiles is required", domain.ErrInvalid)
	}
	if deps.Resumes == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: Resumes is required", domain.ErrInvalid)
	}
	if deps.Versions == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: Versions is required", domain.ErrInvalid)
	}
	if deps.Reader == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: Reader is required", domain.ErrInvalid)
	}
	if deps.Access == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: access facade is required", domain.ErrInvalid)
	}
	if deps.Files == nil {
		return nil, fmt.Errorf("initialize candidatequery: %w: Files is required", domain.ErrInvalid)
	}

	return &Service{
		deps: deps,
	}, nil
}
