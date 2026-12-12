package filecleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface{ Now() time.Time }
type IDs interface{ New() uuid.UUID }
type Storage interface {
	EnsureMultipart(context.Context, storage.Multipart) (string, error)
	CompleteMultipart(context.Context, storage.Multipart) (storage.Object, error)
	Purge(context.Context, string) (bool, error)
}

type Backoff interface{ Delay(int) time.Duration }
type Config struct {
	BatchSize        int
	MaxAttempts      int
	Lease            time.Duration
	OperationTimeout time.Duration
	ReconcileAfter   time.Duration
}

func (c Config) Validate() error {
	if c.BatchSize <= 0 || c.MaxAttempts <= 0 || c.OperationTimeout <= 0 || c.Lease <= c.OperationTimeout || c.ReconcileAfter <= 0 {
		return fmt.Errorf("cleanup limits must be positive, lease must exceed operation timeout")
	}
	return nil
}

type Service struct {
	files        FileRepository
	sessions     SessionRepository
	bindings     BindingRepository
	jobs         CleanupRepository
	transactions TransactionManager
	storage      Storage
	backoff      Backoff
	clock        Clock
	ids          IDs
	retention    policy.Retention
	cfg          Config
}

func NewService(
	files FileRepository,
	sessions SessionRepository,
	bindings BindingRepository,
	jobs CleanupRepository,
	transactions TransactionManager,
	storage Storage,
	backoff Backoff,
	clock Clock,
	ids IDs,
	cfg Config,
	retention policy.Retention,
) (*Service, error) {
	if files == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency files is required", nil)
	}
	if sessions == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency sessions is required", nil)
	}
	if bindings == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency bindings is required", nil)
	}
	if jobs == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency jobs is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency transactions is required", nil)
	}
	if storage == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency storage is required", nil)
	}
	if backoff == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency backoff is required", nil)
	}
	if clock == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency clock is required", nil)
	}
	if ids == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency ids is required", nil)
	}
	if err := retention.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "file_retention_invalid", "invalid file retention policy", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "file_config_invalid", "invalid file service configuration", err)
	}
	return &Service{
		files:        files,
		sessions:     sessions,
		bindings:     bindings,
		jobs:         jobs,
		transactions: transactions,
		storage:      storage,
		backoff:      backoff,
		clock:        clock,
		ids:          ids,
		retention:    retention,
		cfg:          cfg,
	}, nil
}
