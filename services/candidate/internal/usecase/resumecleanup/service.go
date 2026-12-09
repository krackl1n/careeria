package resumecleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
)

type FileService interface {
	Lookup(context.Context, uuid.UUID) (file.Observation, error)
	Release(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) error
}

type JobRepository interface {
	LockPending(context.Context, int, time.Time) ([]*cleanup.Job, error)
	GetMany(context.Context, []uuid.UUID) ([]*cleanup.Job, error)
	UpdateBatch(context.Context, []*cleanup.Job, []int64) error
}

type BindingReader interface {
	GetMany(context.Context, []uuid.UUID) ([]cleanup.Binding, error)
}

type RetrySchedule interface {
	Next(int, time.Time) time.Time
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type IDGenerator interface{ New() uuid.UUID }
type Clock interface{ Now() time.Time }

type Dependencies struct {
	Transactions TransactionManager
	IDs          IDGenerator
	Jobs         JobRepository
	Bindings     BindingReader
	Files        FileService
	Clock        Clock
	Retry        RetrySchedule
}

type Options struct {
	BatchSize int
	Lease     time.Duration
}

type Service struct {
	deps    Dependencies
	options Options
}

func NewService(deps Dependencies, options Options) (*Service, error) {
	for _, dependency := range []struct {
		name    string
		missing bool
	}{
		{
			"transactions",
			deps.Transactions == nil,
		},
		{
			"IDs",
			deps.IDs == nil,
		},
		{
			"jobs",
			deps.Jobs == nil,
		},
		{
			"bindings",
			deps.Bindings == nil,
		},
		{
			"files",
			deps.Files == nil,
		},
		{
			"clock",
			deps.Clock == nil,
		},
		{
			"retry schedule",
			deps.Retry == nil,
		},
	} {
		if dependency.missing {
			return nil, fmt.Errorf("initialize resumecleanup: %w: %s is required", domain.ErrInvalid, dependency.name)
		}
	}
	if options.BatchSize < 1 || options.BatchSize > 100 || options.Lease <= 0 {
		return nil, fmt.Errorf("initialize resumecleanup: %w: invalid batch options", domain.ErrInvalid)
	}
	return &Service{
		deps:    deps,
		options: options,
	}, nil
}
