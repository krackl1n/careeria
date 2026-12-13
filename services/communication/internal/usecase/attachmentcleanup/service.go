package attachmentcleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

type Clock interface{ Now() time.Time }
type IDGenerator interface{ New() uuid.UUID }
type FileBindings interface {
	Release(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}

type RetrySchedule interface {
	Next(int, time.Time) time.Time
}

type Config struct {
	BatchSize        int
	Lease            time.Duration
	OperationTimeout time.Duration
	MaxAttempts      int
}

func (c Config) Validate() error {
	if c.BatchSize < 1 || c.BatchSize > 1000 || c.OperationTimeout <= 0 || c.Lease <= c.OperationTimeout || c.MaxAttempts < 1 {
		return fmt.Errorf("positive cleanup limits and lease exceeding operation timeout are required")
	}

	return nil
}

type Service struct {
	jobs         JobRepository
	transactions TransactionManager
	files        FileBindings
	clock        Clock
	ids          IDGenerator
	schedule     RetrySchedule
	cfg          Config
}

func NewService(
	jobs JobRepository,
	transactions TransactionManager,
	files FileBindings,
	clock Clock,
	ids IDGenerator,
	schedule RetrySchedule,
	cfg Config,
) (*Service, error) {
	if jobs == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "cleanup dependency jobs is required", nil)
	}

	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "cleanup dependency transactions is required", nil)
	}

	if files == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "cleanup dependency files is required", nil)
	}

	if clock == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "cleanup dependency clock is required", nil)
	}

	if ids == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "cleanup dependency ids is required", nil)
	}

	if schedule == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "cleanup dependency schedule is required", nil)
	}

	if err := cfg.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "communication_cleanup_invalid", "invalid cleanup configuration", err)
	}

	return &Service{jobs: jobs, transactions: transactions, files: files, clock: clock, ids: ids, schedule: schedule, cfg: cfg}, nil
}
