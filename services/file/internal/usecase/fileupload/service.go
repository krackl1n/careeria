package fileupload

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

type Policies interface {
	ForPurpose(string) (policy.Content, error)
}

type Hasher interface{ Hash(...any) (string, error) }
type Storage interface {
	EnsureMultipart(context.Context, storage.Multipart) (string, error)
	CompleteMultipart(context.Context, storage.Multipart) (storage.Object, error)
	SignUploadPart(context.Context, storage.Multipart, int32, time.Time) (storage.SignedURL, error)
}

type Config struct {
	SessionTTL   time.Duration
	UploadURLTTL time.Duration
}

func (c Config) Validate() error {
	if c.SessionTTL <= 0 || c.UploadURLTTL <= 0 || c.UploadURLTTL > c.SessionTTL {
		return fmt.Errorf("upload TTLs must be positive, URL TTL must fit the session")
	}
	return nil
}

type Service struct {
	files        FileRepository
	sessions     SessionRepository
	bindings     BindingRepository
	jobs         CleanupRepository
	transactions TransactionManager
	authorizer   Authorizer
	policies     Policies
	storage      Storage
	hasher       Hasher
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
	authorizer Authorizer,
	policies Policies,
	storage Storage,
	hasher Hasher,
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
	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency authorizer is required", nil)
	}
	if policies == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency policies is required", nil)
	}
	if storage == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency storage is required", nil)
	}
	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency hasher is required", nil)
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
		authorizer:   authorizer,
		policies:     policies,
		storage:      storage,
		hasher:       hasher,
		clock:        clock,
		ids:          ids,
		retention:    retention,
		cfg:          cfg,
	}, nil
}
