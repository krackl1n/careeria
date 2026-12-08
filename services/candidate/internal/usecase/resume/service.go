package resume

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type BindingReader interface {
	GetMany(context.Context, []uuid.UUID) ([]cleanup.Binding, error)
}

type FileService interface {
	Begin(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string) (file.UploadResult, error)
	Complete(context.Context, uuid.UUID) (file.Observation, error)
	Lookup(context.Context, uuid.UUID) (file.Observation, error)
}

type PreferenceRepository interface {
	Get(context.Context, uuid.UUID) (*resumepreference.Preference, error)
	Create(context.Context, *resumepreference.Preference) error
	Update(context.Context, *resumepreference.Preference, int64) error
}

type ResumeRepository interface {
	Get(context.Context, uuid.UUID) (*resume.Resume, error)
	Create(context.Context, *resume.Resume, uuid.UUID, string) error
	Update(context.Context, *resume.Resume, int64) error
	LastOrdinal(context.Context, uuid.UUID) (int32, error)
}

type VersionReader interface {
	ListVersions(context.Context, uuid.UUID, int, *int32) (view.VersionPage, error)
}

type VersionRepository interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
	Create(context.Context, *resumeversion.Version) error
	Update(context.Context, *resumeversion.Version, int64) error
	GetByOperation(context.Context, uuid.UUID) (*resumeversion.Version, error)
	FindUnfinished(context.Context, time.Time, int) ([]*resumeversion.Version, error)
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface{ Now() time.Time }

type IDGenerator interface{ New() uuid.UUID }

type Access interface {
	Profile(context.Context, uuid.UUID, uuid.UUID) (*profile.Profile, error)
	Guard(context.Context, uuid.UUID, uuid.UUID, int64) (int64, error)
	Resume(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*resume.Resume, error)
	Version(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*resumeversion.Version, *resume.Resume, error)
}

type Fingerprints interface {
	Resume(uuid.UUID, uuid.UUID, string, string, string) (string, error)
	ResumeVersion(uuid.UUID, uuid.UUID, uuid.UUID, string) (string, error)
}

type EventRecorder interface {
	Publish(context.Context, string, uuid.UUID, int64) error
}

type Uploads interface {
	Begin(context.Context, uuid.UUID, uuid.UUID, int64, *resumeversion.Version) (upload.Upload, error)
	Retry(context.Context, uuid.UUID, uuid.UUID, int64, *resumeversion.Version, string) (upload.Upload, error)
	Apply(context.Context, uuid.UUID, uuid.UUID, int64, uuid.UUID, int64, file.Observation, bool) (upload.Upload, error)
	Expire(context.Context, uuid.UUID, resumeversion.Version) error
	ScheduleMany(context.Context, []resumeversion.Version, string) error
	Schedule(context.Context, uuid.UUID, resumeversion.Version, *uuid.UUID, string) error
}

type Dependencies struct {
	Uploads      Uploads
	Events       EventRecorder
	Fingerprints Fingerprints
	Access       Access
	Bindings     BindingReader
	Transactions TransactionManager
	Clock        Clock
	IDs          IDGenerator
	Resumes      ResumeRepository
	Versions     VersionRepository
	Preferences  PreferenceRepository
	Reader       VersionReader
	Files        FileService
}

type Service struct {
	deps Dependencies
}

var errNoChange = errors.New("no resume changes")

func NewService(deps Dependencies) (*Service, error) {
	if deps.Access == nil {
		return nil, fmt.Errorf("initialize resume: %w: access facade is required", domain.ErrInvalid)
	}
	if deps.Bindings == nil {
		return nil, fmt.Errorf("initialize resume: %w: binding reader is required", domain.ErrInvalid)
	}
	if deps.Events == nil {
		return nil, fmt.Errorf("initialize resume: %w: event recorder is required", domain.ErrInvalid)
	}
	if deps.Transactions == nil {
		return nil, fmt.Errorf("initialize resume: %w: Transactions is required", domain.ErrInvalid)
	}
	if deps.Clock == nil {
		return nil, fmt.Errorf("initialize resume: %w: Clock is required", domain.ErrInvalid)
	}
	if deps.IDs == nil {
		return nil, fmt.Errorf("initialize resume: %w: IDs is required", domain.ErrInvalid)
	}

	if deps.Resumes == nil {
		return nil, fmt.Errorf("initialize resume: %w: Resumes is required", domain.ErrInvalid)
	}
	if deps.Versions == nil {
		return nil, fmt.Errorf("initialize resume: %w: Versions is required", domain.ErrInvalid)
	}
	if deps.Preferences == nil {
		return nil, fmt.Errorf("initialize resume: %w: Preferences is required", domain.ErrInvalid)
	}
	if deps.Reader == nil {
		return nil, fmt.Errorf("initialize resume: %w: Reader is required", domain.ErrInvalid)
	}
	if deps.Uploads == nil || deps.Fingerprints == nil {
		return nil, fmt.Errorf("initialize resume: %w: uploads facade and fingerprints are required", domain.ErrInvalid)
	}
	if deps.Files == nil {
		return nil, fmt.Errorf("initialize resume: %w: Files is required", domain.ErrInvalid)
	}

	return &Service{
		deps: deps,
	}, nil
}
