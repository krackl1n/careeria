package sessionexecution

import (
	"time"

	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

type Service struct {
	templates     TemplateRepository
	revisions     RevisionRepository
	sessions      SessionRepository
	submissions   SubmissionRepository
	reviews       ReviewRepository
	jobs          RunnerJobs
	requests      CreationRequests
	view          AssessmentView
	outbox        OutboxRepository
	transactions  TransactionManager
	authorizer    Authorizer
	candidates    CandidateDirectory
	applications  Applications
	identities    IdentityDirectory
	liveCoding    LiveCoding
	calculator    Calculator
	clock         Clock
	ids           IDGenerator
	encoder       EventEncoder
	hasher        RequestHasher
	creationRetry CreationRetry
	liveTokenTTL  time.Duration
}

func NewService(
	templates TemplateRepository,
	revisions RevisionRepository,
	sessions SessionRepository,
	submissions SubmissionRepository,
	reviews ReviewRepository,
	jobs RunnerJobs,
	requests CreationRequests,
	view AssessmentView,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	candidates CandidateDirectory,
	applications Applications,
	identities IdentityDirectory,
	liveCoding LiveCoding,
	calculator Calculator,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	hasher RequestHasher,
	creationRetry CreationRetry,
	liveTokenTTL time.Duration,
) (*Service, error) {
	if templates == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency templates is required", nil)
	}
	if revisions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency revisions is required", nil)
	}
	if sessions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency sessions is required", nil)
	}
	if submissions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency submissions is required", nil)
	}
	if reviews == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency reviews is required", nil)
	}
	if jobs == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency jobs is required", nil)
	}
	if requests == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency requests is required", nil)
	}
	if view == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency view is required", nil)
	}
	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency outbox is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency transactions is required", nil)
	}
	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency authorizer is required", nil)
	}
	if candidates == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency candidates is required", nil)
	}
	if applications == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency applications is required", nil)
	}
	if identities == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency identities is required", nil)
	}
	if liveCoding == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency liveCoding is required", nil)
	}
	if calculator == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency calculator is required", nil)
	}
	if clock == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency clock is required", nil)
	}
	if ids == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency ids is required", nil)
	}
	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency encoder is required", nil)
	}
	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency hasher is required", nil)
	}
	if creationRetry == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexecution dependency creationRetry is required", nil)
	}
	if liveTokenTTL <= 0 {
		return nil, apperr.New(apperr.Internal, "assessment_policy_invalid", "live coding token TTL must be positive", nil)
	}

	return &Service{
		templates:     templates,
		revisions:     revisions,
		sessions:      sessions,
		submissions:   submissions,
		reviews:       reviews,
		jobs:          jobs,
		requests:      requests,
		view:          view,
		outbox:        outbox,
		transactions:  transactions,
		authorizer:    authorizer,
		candidates:    candidates,
		applications:  applications,
		identities:    identities,
		liveCoding:    liveCoding,
		calculator:    calculator,
		clock:         clock,
		ids:           ids,
		encoder:       encoder,
		hasher:        hasher,
		creationRetry: creationRetry,
		liveTokenTTL:  liveTokenTTL,
	}, nil
}
