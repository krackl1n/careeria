package assessmenttemplate

import (
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

type Service struct {
	templates     TemplateRepository
	revisions     RevisionRepository
	requests      CreationRequests
	outbox        OutboxRepository
	transactions  TransactionManager
	authorizer    Authorizer
	files         TestSuites
	languages     Languages
	policies      ScoringPolicies
	clock         Clock
	ids           IDGenerator
	encoder       EventEncoder
	hasher        RequestHasher
	creationRetry CreationRetry
}

func NewService(
	templates TemplateRepository,
	revisions RevisionRepository,
	requests CreationRequests,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	files TestSuites,
	languages Languages,
	policies ScoringPolicies,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	hasher RequestHasher,
	creationRetry CreationRetry,
) (*Service, error) {
	if templates == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency templates is required", nil)
	}
	if revisions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency revisions is required", nil)
	}
	if requests == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency requests is required", nil)
	}
	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency outbox is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency transactions is required", nil)
	}
	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency authorizer is required", nil)
	}
	if files == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency files is required", nil)
	}
	if languages == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency languages is required", nil)
	}
	if policies == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency policies is required", nil)
	}
	if clock == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency clock is required", nil)
	}
	if ids == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency ids is required", nil)
	}
	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency encoder is required", nil)
	}
	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency hasher is required", nil)
	}
	if creationRetry == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "assessmenttemplate dependency creationRetry is required", nil)
	}

	return &Service{
		templates:     templates,
		revisions:     revisions,
		requests:      requests,
		outbox:        outbox,
		transactions:  transactions,
		authorizer:    authorizer,
		files:         files,
		languages:     languages,
		policies:      policies,
		clock:         clock,
		ids:           ids,
		encoder:       encoder,
		hasher:        hasher,
		creationRetry: creationRetry,
	}, nil
}
