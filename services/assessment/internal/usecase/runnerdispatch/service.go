package runnerdispatch

import (
	"time"

	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

type Service struct {
	jobs         JobRepository
	submissions  SubmissionRepository
	runner       Runner
	schedule     RetrySchedule
	outbox       OutboxRepository
	transactions TransactionManager
	clock        Clock
	ids          IDGenerator
	encoder      EventEncoder
	lease        time.Duration
	maxAttempts  int
}

func NewService(
	jobs JobRepository,
	submissions SubmissionRepository,
	runner Runner,
	schedule RetrySchedule,
	outbox OutboxRepository,
	transactions TransactionManager,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	lease time.Duration,
	maxAttempts int,
) (*Service, error) {
	if jobs == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency jobs is required", nil)
	}
	if submissions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency submissions is required", nil)
	}
	if runner == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency runner is required", nil)
	}
	if schedule == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency schedule is required", nil)
	}
	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency outbox is required", nil)
	}
	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency transactions is required", nil)
	}
	if clock == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency clock is required", nil)
	}
	if ids == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency ids is required", nil)
	}
	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "assessment_dependency_missing", "runnerdispatch dependency encoder is required", nil)
	}
	if lease <= 0 || maxAttempts < 1 {
		return nil, apperr.New(apperr.Internal, "assessment_runner_policy_invalid", "positive runner lease and attempts are required", nil)
	}

	return &Service{
		jobs:         jobs,
		submissions:  submissions,
		runner:       runner,
		schedule:     schedule,
		outbox:       outbox,
		transactions: transactions,
		clock:        clock,
		ids:          ids,
		encoder:      encoder,
		lease:        lease,
		maxAttempts:  maxAttempts,
	}, nil
}
