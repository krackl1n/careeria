package offer

import (
	"context"
	"time"

	"github.com/google/uuid"
	applicationdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	eventdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	offerdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

type OfferRepository interface {
	GetActiveByApplicationID(context.Context, uuid.UUID) (*offerdomain.JobOffer, error)
	Create(ctx context.Context, offer *offerdomain.JobOffer) error
	Update(ctx context.Context, offer *offerdomain.JobOffer, expected int64) error
	GetByID(ctx context.Context, id uuid.UUID) (*offerdomain.JobOffer, error)
	Lock(context.Context, uuid.UUID) (*offerdomain.JobOffer, error)
	GetByApplicationID(ctx context.Context, appID uuid.UUID) (*offerdomain.JobOffer, error)
}

type ApplicationRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*applicationdomain.JobApplication, error)
	Lock(context.Context, uuid.UUID) (*applicationdomain.JobApplication, error)
	Update(ctx context.Context, app *applicationdomain.JobApplication, expected int64) error
}

type OutboxRepository interface {
	Save(ctx context.Context, message eventdomain.Message) error
}

type Authorizer interface {
	CanManageOffer(ctx context.Context, actorID, appID uuid.UUID) error
	CanViewOffer(context.Context, uuid.UUID, uuid.UUID) error
	CanRespondToOffer(ctx context.Context, actorID, appID uuid.UUID) error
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

type InterviewRepository interface {
	ListByApplicationID(context.Context, uuid.UUID) ([]*interviewdomain.Interview, error)
}
type OfferEligibility interface {
	CanPrepareOffer(*applicationdomain.JobApplication, []*interviewdomain.Interview) error
}

type Service struct {
	interviews   InterviewRepository
	eligibility  OfferEligibility
	offerRepo    OfferRepository
	appRepo      ApplicationRepository
	outboxRepo   OutboxRepository
	authorizer   Authorizer
	txManager    TransactionManager
	eventFactory EventFactory
	clock        Clock
	idGen        IDGenerator
}

func NewService(
	offerRepo OfferRepository,
	appRepo ApplicationRepository,
	outboxRepo OutboxRepository,
	authorizer Authorizer,
	txManager TransactionManager,
	eventFactory EventFactory,
	clock Clock,
	idGen IDGenerator,
	interviews InterviewRepository,
	eligibility OfferEligibility,
) (*Service, error) {
	if offerRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency offerRepo is required", nil)
	}
	if appRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency appRepo is required", nil)
	}
	if outboxRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency outboxRepo is required", nil)
	}
	if authorizer == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency authorizer is required", nil)
	}
	if txManager == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency txManager is required", nil)
	}
	if eventFactory == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency eventFactory is required", nil)
	}
	if clock == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency clock is required", nil)
	}
	if idGen == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency idGen is required", nil)
	}
	if interviews == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency interviews is required", nil)
	}
	if eligibility == nil {
		return nil, apperr.Internal("hiring_dependency_required", "offer dependency eligibility is required", nil)
	}

	return &Service{
		interviews:   interviews,
		eligibility:  eligibility,
		offerRepo:    offerRepo,
		appRepo:      appRepo,
		outboxRepo:   outboxRepo,
		authorizer:   authorizer,
		txManager:    txManager,
		eventFactory: eventFactory,
		clock:        clock,
		idGen:        idGen,
	}, nil
}

type EventFactory interface {
	Create(eventdomain.Type, eventdomain.AggregateType, uuid.UUID, *int64, any, time.Time) (eventdomain.Message, error)
}
