package vacancy

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

var (
	ErrInvalidInput        = apperr.New(apperr.TypeInvalidArgument, "vacancy_invalid_input", "invalid vacancy input", nil)
	ErrIdempotencyConflict = domain.ErrIdempotencyConflict
)

type Repository interface {
	Create(context.Context, *domain.Vacancy, uuid.UUID, string) error
	Get(context.Context, uuid.UUID) (*domain.Vacancy, error)
	Update(context.Context, *domain.Vacancy, int64) error
}

type EventRecorder interface {
	Publish(context.Context, string, *domain.Vacancy) error
}

type Fingerprints interface {
	Draft(uuid.UUID, uuid.UUID, uuid.UUID, domain.JobDescription) (string, error)
}

type CreationReader interface {
	Get(context.Context, uuid.UUID) (*domain.Vacancy, string, error)
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface{ Now() time.Time }

type IDGenerator interface{ New() uuid.UUID }

type Service struct {
	creations    CreationReader
	repository   Repository
	events       EventRecorder
	fingerprints Fingerprints
	transactions TransactionManager
	clock        Clock
	ids          IDGenerator
}

func NewService(
	repo Repository,
	events EventRecorder,
	transactions TransactionManager,
	clock Clock,
	ids IDGenerator,
	creations CreationReader,
	fingerprints Fingerprints,
) (*Service, error) {
	if creations == nil || fingerprints == nil || repo == nil || events == nil || transactions == nil || clock == nil || ids == nil {
		return nil, fmt.Errorf("initialize vacancy service: %w: repository, outbox, transaction manager, clock and ID generator are required", domain.ErrInvalidVacancy)
	}

	return &Service{
		repository:   repo,
		creations:    creations,
		fingerprints: fingerprints,
		events:       events,
		transactions: transactions,
		clock:        clock,
		ids:          ids,
	}, nil
}
