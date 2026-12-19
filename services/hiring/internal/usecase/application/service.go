package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	applicationdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	eventdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	policydomain "github.com/krackl1n/careeria/services/hiring/internal/domain/policy"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

type Eligibility interface {
	ResumeTitle(context.Context, uuid.UUID, uuid.UUID, string, string) (string, error)
	RequireApplicable(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (applicationdomain.VacancySnapshot, error)
}

type ApplicationRepository interface {
	ListScoped(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, int) ([]*applicationdomain.JobApplication, error)
	History(context.Context, uuid.UUID) ([]applicationdomain.StageTransition, error)
	Create(ctx context.Context, app *applicationdomain.JobApplication) error
	Update(ctx context.Context, app *applicationdomain.JobApplication, expected int64) error
	GetByID(ctx context.Context, id uuid.UUID) (*applicationdomain.JobApplication, error)
	Lock(context.Context, uuid.UUID) (*applicationdomain.JobApplication, error)
	GetActiveByCandidateAndVacancy(ctx context.Context, candidateID, vacancyID uuid.UUID) (*applicationdomain.JobApplication, error)
}

type InterviewRepository interface {
	ListByApplicationID(ctx context.Context, appID uuid.UUID) ([]*interviewdomain.Interview, error)
}

type OutboxRepository interface {
	Save(ctx context.Context, message eventdomain.Message) error
}

type Authorizer interface {
	CanApplyVacancy(ctx context.Context, actorID, candidateID, vacancyID uuid.UUID) error
	CanManageApplication(ctx context.Context, actorID, appID uuid.UUID) error
	CanWithdrawApplication(context.Context, uuid.UUID, uuid.UUID) error
	CanViewApplication(context.Context, uuid.UUID, uuid.UUID) error
}

type TransactionManager interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() uuid.UUID
}

type Service struct {
	reviews       ReviewStore
	directory     ReviewDirectory
	eligibility   Eligibility
	appRepo       ApplicationRepository
	interviewRepo InterviewRepository
	outboxRepo    OutboxRepository
	authorizer    Authorizer
	offerPolicy   *policydomain.OfferEligibilityPolicy
	txManager     TransactionManager
	eventFactory  EventFactory
	clock         Clock
	idGen         IDGenerator
}

func NewService(
	appRepo ApplicationRepository,
	interviewRepo InterviewRepository,
	outboxRepo OutboxRepository,
	authorizer Authorizer,
	offerPolicy *policydomain.OfferEligibilityPolicy,
	txManager TransactionManager,
	eventFactory EventFactory,
	clock Clock,
	idGen IDGenerator,
	eligibility Eligibility,
) (*Service, error) {
	if eligibility == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application eligibility is required", nil)
	}
	if appRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency appRepo is required", nil)
	}
	if interviewRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency interviewRepo is required", nil)
	}
	if outboxRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency outboxRepo is required", nil)
	}
	if authorizer == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency authorizer is required", nil)
	}
	if offerPolicy == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency offerPolicy is required", nil)
	}
	if txManager == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency txManager is required", nil)
	}
	if eventFactory == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency eventFactory is required", nil)
	}
	if clock == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency clock is required", nil)
	}
	if idGen == nil {
		return nil, apperr.Internal("hiring_dependency_required", "application dependency idGen is required", nil)
	}

	return &Service{
		eligibility:   eligibility,
		appRepo:       appRepo,
		interviewRepo: interviewRepo,
		outboxRepo:    outboxRepo,
		authorizer:    authorizer,
		offerPolicy:   offerPolicy,
		txManager:     txManager,
		eventFactory:  eventFactory,
		clock:         clock,
		idGen:         idGen,
	}, nil
}

type EventFactory interface {
	Create(eventdomain.Type, eventdomain.AggregateType, uuid.UUID, *int64, any, time.Time) (eventdomain.Message, error)
}
