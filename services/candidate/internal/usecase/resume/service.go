package resume

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/clock"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/event"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
	policy "github.com/krackl1n/careeria/services/candidate/internal/policy"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

type CleanupQueue interface {
	Enqueue(context.Context, view.CleanupJob) error
}

type FileService interface {
	Begin(context.Context, file.UploadRequest) (file.BeginResult, error)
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
	GetByCreateRequest(context.Context, uuid.UUID) (*resume.Resume, string, error)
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

type ProfileRepository interface {
	Lock(context.Context, uuid.UUID) (*profile.Profile, error)
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
	GuardActive(context.Context, uuid.UUID, uuid.UUID, int64, time.Time) (int64, error)
}

type OutboxWriter interface {
	Create(context.Context, event.Message) error
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type IDGenerator interface{ New() uuid.UUID }

type Dependencies struct {
	Profiles     ProfileRepository
	Outbox       OutboxWriter
	Transactions TransactionManager
	Clock        clock.Clock
	IDs          IDGenerator
	Resumes      ResumeRepository
	Versions     VersionRepository
	Preferences  PreferenceRepository
	Reader       VersionReader
	Cleanup      CleanupQueue
	Files        FileService
}

type Service struct {
	deps   Dependencies
	limits policy.Limits
}

var errNoChange = errors.New("no resume changes")

func NewService(deps Dependencies, limits policy.Limits) (*Service, error) {
	if deps.Profiles == nil || deps.Outbox == nil || deps.Transactions == nil || deps.Clock == nil || deps.IDs == nil {
		return nil, domain.ErrInvalid
	}

	if err := limits.Validate(); err != nil {
		return nil, err
	}

	if deps.Resumes == nil || deps.Versions == nil || deps.Preferences == nil || deps.Reader == nil || deps.Cleanup == nil || deps.Files == nil {
		return nil, domain.ErrInvalid
	}

	limits.ResumeMediaTypes = append([]string(nil), limits.ResumeMediaTypes...)
	return &Service{
		deps:   deps,
		limits: limits,
	}, nil
}
