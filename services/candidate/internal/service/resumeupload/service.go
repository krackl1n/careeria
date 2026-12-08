package resumeupload

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type CleanupQueue interface {
	GetByVersions(context.Context, []uuid.UUID) ([]*cleanup.Job, error)
	CreateBatch(context.Context, []*cleanup.Job) error
	UpdateBatch(context.Context, []*cleanup.Job, []int64) error
}

type FileService interface {
	Begin(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string) (file.UploadResult, error)
}

type ResumeRepository interface {
	Update(context.Context, *resume.Resume, int64) error
}

type VersionRepository interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
	Update(context.Context, *resumeversion.Version, int64) error
}

type ProfileRepository interface {
	Lock(context.Context, uuid.UUID) (*profile.Profile, error)
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface{ Now() time.Time }

type Access interface {
	Profile(context.Context, uuid.UUID, uuid.UUID) (*profile.Profile, error)
	Guard(context.Context, uuid.UUID, uuid.UUID, int64) (int64, error)
	Resume(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*resume.Resume, error)
	Version(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*resumeversion.Version, *resume.Resume, error)
}

type EventRecorder interface {
	Publish(context.Context, string, uuid.UUID, int64) error
}

type Dependencies struct {
	Events       EventRecorder
	Access       Access
	Profiles     ProfileRepository
	Transactions TransactionManager
	Clock        Clock
	Resumes      ResumeRepository
	Versions     VersionRepository
	Cleanup      CleanupQueue
	Files        FileService
}

type Service struct{ deps Dependencies }

var errNoChange = errors.New("no upload changes")

func New(deps Dependencies) *Service { return &Service{deps: deps} }
