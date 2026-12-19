package interview

import (
	"context"
	"time"

	"github.com/google/uuid"
	applicationdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	eventdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

type InterviewRepository interface {
	Create(ctx context.Context, it *interviewdomain.Interview) error
	Update(ctx context.Context, it *interviewdomain.Interview, expected int64) error
	GetByID(ctx context.Context, id uuid.UUID) (*interviewdomain.Interview, error)
	Lock(context.Context, uuid.UUID) (*interviewdomain.Interview, error)
	ListByApplicationID(ctx context.Context, appID uuid.UUID) ([]*interviewdomain.Interview, error)
}

type ApplicationStageChecker interface {
	GetByID(context.Context, uuid.UUID) (*applicationdomain.JobApplication, error)
	Lock(context.Context, uuid.UUID) (*applicationdomain.JobApplication, error)
	LockStage(context.Context, uuid.UUID) (applicationdomain.PipelineStage, error)
}

type OutboxRepository interface {
	Save(ctx context.Context, message eventdomain.Message) error
}

type Authorizer interface {
	CanViewApplication(context.Context, uuid.UUID, uuid.UUID) error
	CanManageInterview(ctx context.Context, actorID, appID uuid.UUID) error
	CanSubmitFeedback(ctx context.Context, actorID, interviewID uuid.UUID) error
	CanAccessInterview(context.Context, uuid.UUID, uuid.UUID) error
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
	interviewRepo InterviewRepository
	appChecker    ApplicationStageChecker
	roomStrategy  MeetingRooms
	outboxRepo    OutboxRepository
	authorizer    Authorizer
	txManager     TransactionManager
	eventFactory  EventFactory
	clock         Clock
	idGen         IDGenerator
}

func NewService(
	interviewRepo InterviewRepository,
	appChecker ApplicationStageChecker,
	roomStrategy MeetingRooms,
	outboxRepo OutboxRepository,
	authorizer Authorizer,
	txManager TransactionManager,
	eventFactory EventFactory,
	clock Clock,
	idGen IDGenerator,
) (*Service, error) {
	if interviewRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency interviewRepo is required", nil)
	}
	if appChecker == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency appChecker is required", nil)
	}
	if roomStrategy == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency roomStrategy is required", nil)
	}
	if outboxRepo == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency outboxRepo is required", nil)
	}
	if authorizer == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency authorizer is required", nil)
	}
	if txManager == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency txManager is required", nil)
	}
	if eventFactory == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency eventFactory is required", nil)
	}
	if clock == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency clock is required", nil)
	}
	if idGen == nil {
		return nil, apperr.Internal("hiring_dependency_required", "interview dependency idGen is required", nil)
	}

	return &Service{
		interviewRepo: interviewRepo,
		appChecker:    appChecker,
		roomStrategy:  roomStrategy,
		outboxRepo:    outboxRepo,
		authorizer:    authorizer,
		txManager:     txManager,
		eventFactory:  eventFactory,
		clock:         clock,
		idGen:         idGen,
	}, nil
}

type EventFactory interface {
	Create(eventdomain.Type, eventdomain.AggregateType, uuid.UUID, *int64, any, time.Time) (eventdomain.Message, error)
}

type MeetingRooms interface {
	Provision(
		ctx context.Context,
		format interviewdomain.MeetingFormat,
		interviewID uuid.UUID,
		applicationID uuid.UUID,
		kind interviewdomain.InterviewType,
		start time.Time,
		end time.Time,
		location string,
	) (string, error)
	Access(
		ctx context.Context,
		format interviewdomain.MeetingFormat,
		interviewID uuid.UUID,
		actorID uuid.UUID,
		role interviewdomain.ParticipantRole,
		meetingURL string,
	) (interviewdomain.MeetingAccess, error)
	Teardown(
		ctx context.Context,
		format interviewdomain.MeetingFormat,
		interviewID uuid.UUID,
		meetingURL string,
	) error
}
