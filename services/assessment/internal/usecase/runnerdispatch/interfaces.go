package runnerdispatch

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() uuid.UUID
}

type EventEncoder interface {
	Encode(any) ([]byte, error)
}

type OutboxRepository interface {
	CreateMany(context.Context, []uuid.UUID, []uuid.UUID, []uuid.UUID, string, string, []int64, [][]byte, time.Time) error
}

type Runner interface {
	Submit(context.Context, *submission.Submission, uuid.UUID) (submission.Observation, error)
	Poll(context.Context, uuid.UUID) (submission.Observation, error)
}

type RetrySchedule interface {
	Next(int, time.Time) time.Time
}

type JobRepository interface {
	LockDue(context.Context, time.Time, int) ([]*runnerjob.Job, error)
	LockExpired(context.Context, time.Time, int) ([]*runnerjob.Job, error)
	LockMany(context.Context, []uuid.UUID) ([]*runnerjob.Job, error)
	UpdateMany(context.Context, []*runnerjob.Job, []int64) error
}

type SubmissionRepository interface {
	GetExecutions(context.Context, []uuid.UUID) ([]readmodel.Execution, error)
	LockMany(context.Context, []uuid.UUID) ([]*submission.Submission, error)
	UpdateMany(context.Context, []*submission.Submission, []int64) error
	ListRunning(context.Context, int, *readmodel.TimeCursor) (readmodel.SubmissionPage, error)
}
