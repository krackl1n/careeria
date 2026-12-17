package filecheck

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface{ Now() time.Time }
type IDs interface{ New() uuid.UUID }
type Policies interface {
	ForPurpose(string) (policy.Content, error)
}

type Inspector interface {
	Inspect(context.Context, storage.Object) (content.Metadata, error)
}

type Scanner interface {
	Check(context.Context, storage.Object, check.Type, uuid.UUID) (check.Outcome, error)
}

type Config struct{ InspectionTimeout time.Duration }

func (c Config) Validate() error {
	if c.InspectionTimeout <= 0 {
		return fmt.Errorf("inspection timeout must be positive")
	}
	return nil
}

type Service struct {
	files        FileRepository
	sessions     SessionRepository
	bindings     BindingRepository
	checks       CheckRepository
	transactions TransactionManager
	policies     Policies
	inspector    Inspector
	scanner      Scanner
	clock        Clock
	ids          IDs
	cfg          Config
}

func NewService(
	files FileRepository,
	sessions SessionRepository,
	bindings BindingRepository,
	checks CheckRepository,
	transactions TransactionManager,
	policies Policies,
	inspector Inspector,
	scanner Scanner,
	clock Clock,
	ids IDs,
	cfg Config,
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
	if checks == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency checks is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency transactions is required", nil)
	}
	if policies == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency policies is required", nil)
	}
	if inspector == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency inspector is required", nil)
	}
	if scanner == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency scanner is required", nil)
	}
	if clock == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency clock is required", nil)
	}
	if ids == nil {
		return nil, apperr.New(apperr.Internal, "file_dependency_missing", "file dependency ids is required", nil)
	}
	if err := cfg.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "file_config_invalid", "invalid file service configuration", err)
	}
	return &Service{
		files:        files,
		sessions:     sessions,
		bindings:     bindings,
		checks:       checks,
		transactions: transactions,
		policies:     policies,
		inspector:    inspector,
		scanner:      scanner,
		clock:        clock,
		ids:          ids,
		cfg:          cfg,
	}, nil
}
