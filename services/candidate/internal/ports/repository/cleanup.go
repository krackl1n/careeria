package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
)

type ResumeCleanup interface {
	Enqueue(context.Context, resumecleanup.Job) error
	Claim(context.Context, int, time.Time, time.Duration) ([]resumecleanup.Job, error)
	Complete(context.Context, uuid.UUID, uuid.UUID, time.Time) error
	Retry(context.Context, uuid.UUID, uuid.UUID, time.Time, time.Time, string) error
}
