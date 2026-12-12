package filebinding

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface{ Now() time.Time }
type IDs interface{ New() uuid.UUID }
type Authorizer interface {
	Authorize(context.Context, access.Caller, access.Resource, access.Action) error
}

type Storage interface {
	SignDownload(context.Context, storage.Object, time.Time) (storage.SignedURL, error)
}

type Config struct {
	DownloadURLTTL time.Duration
}

func (c Config) Validate() error {
	if c.DownloadURLTTL <= 0 {
		return fmt.Errorf("download TTL must be positive")
	}
	return nil
}

type Service struct {
	files        FileRepository
	bindings     BindingRepository
	sessions     SessionRepository
	jobs         CleanupRepository
	transactions TransactionManager
	authorizer   Authorizer
	storage      Storage
	clock        Clock
	ids          IDs
	retention    policy.Retention
	cfg          Config
}

func NewService(
	files FileRepository,
	bindings BindingRepository,
	sessions SessionRepository,
	jobs CleanupRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	storage Storage,
	clock Clock,
	ids IDs,
	cfg Config,
	retention policy.Retention,
) (*Service, error) {
	if files == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency files is required", nil)
	}
	if bindings == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency bindings is required", nil)
	}
	if sessions == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency sessions is required", nil)
	}
	if jobs == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency jobs is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency transactions is required", nil)
	}
	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency authorizer is required", nil)
	}
	if storage == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency storage is required", nil)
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
		bindings:     bindings,
		sessions:     sessions,
		jobs:         jobs,
		transactions: transactions,
		authorizer:   authorizer,
		storage:      storage,
		clock:        clock,
		ids:          ids,
		retention:    retention,
		cfg:          cfg,
	}, nil
}
