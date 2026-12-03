package resumecleanup

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/clock"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

type FileService interface {
	Lookup(context.Context, uuid.UUID) (file.Observation, error)
	Release(context.Context, file.ReleaseRequest) error
}

type JobRepository interface {
	Claim(context.Context, int, time.Time, time.Duration) ([]view.CleanupJob, error)
	Complete(context.Context, uuid.UUID, uuid.UUID, time.Time) error
	Retry(context.Context, uuid.UUID, uuid.UUID, time.Time, time.Time, string) error
}

type ProfileRepository interface {
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
}

type ResumeRepository interface {
	Get(context.Context, uuid.UUID) (*resume.Resume, error)
}

type VersionRepository interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
}

type Dependencies struct {
	Jobs     JobRepository
	Resumes  ResumeRepository
	Profiles ProfileRepository
	Versions VersionRepository
	Files    FileService
	Clock    clock.Clock
}

type Policy struct {
	BatchSize  int
	Lease      time.Duration
	RetryDelay time.Duration
}

type Service struct {
	deps   Dependencies
	policy Policy
}

func NewService(deps Dependencies, policy Policy) (*Service, error) {
	if deps.Jobs == nil || deps.Resumes == nil || deps.Profiles == nil || deps.Versions == nil || deps.Files == nil || deps.Clock == nil || policy.BatchSize < 1 || policy.BatchSize > 100 || policy.Lease <= 0 || policy.RetryDelay <= 0 {
		return nil, domain.ErrInvalid
	}

	return &Service{
		deps:   deps,
		policy: policy,
	}, nil
}
