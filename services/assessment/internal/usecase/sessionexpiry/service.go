package sessionexpiry

import (
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

type Service struct {
	sessions     SessionRepository
	outbox       OutboxRepository
	transactions TransactionManager
	clock        Clock
	ids          IDGenerator
	encoder      EventEncoder
}

func NewService(
	sessions SessionRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
) (*Service, error) {
	if sessions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexpiry dependency sessions is required", nil)
	}
	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexpiry dependency outbox is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexpiry dependency transactions is required", nil)
	}
	if clock == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexpiry dependency clock is required", nil)
	}
	if ids == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexpiry dependency ids is required", nil)
	}
	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "sessionexpiry dependency encoder is required", nil)
	}

	return &Service{
		sessions:     sessions,
		outbox:       outbox,
		transactions: transactions,
		clock:        clock,
		ids:          ids,
		encoder:      encoder,
	}, nil
}
