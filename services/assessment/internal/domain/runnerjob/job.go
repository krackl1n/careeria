package runnerjob

import (
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

var safeCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

type Job struct {
	SubmissionID      uuid.UUID
	RunnerOperationID uuid.UUID
	Status            Status
	Attempts          int
	NextAttemptAt     time.Time
	LeaseToken        uuid.UUID
	LeaseUntil        time.Time
	LastErrorCode     string
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func New(source *submission.Submission, now time.Time) (*Job, error) {
	if source == nil || source.ID == uuid.Nil || source.RunnerOperationID == uuid.Nil || now.IsZero() || now.Before(source.CreatedAt) {
		return nil, fmt.Errorf("%w: runner job requires a submission, operation and creation time", domain.ErrInvalid)
	}
	if source.Status != submission.Pending {
		return nil, fmt.Errorf("%w: runner jobs are created with pending submissions", domain.ErrState)
	}
	return &Job{
		SubmissionID:      source.ID,
		RunnerOperationID: source.RunnerOperationID,
		Status:            Pending,
		Version:           1,
		CreatedAt:         now.UTC(),
		UpdatedAt:         now.UTC(),
	}, nil
}

func (j *Job) Claim(token uuid.UUID, lease time.Duration, now time.Time) error {
	if err := j.checkChange(now); err != nil {
		return err
	}
	if j.Status != Pending && j.Status != Retry {
		return fmt.Errorf("%w: runner job is not pending", domain.ErrState)
	}
	if token == uuid.Nil || lease <= 0 || j.Attempts == math.MaxInt32 {
		return fmt.Errorf("%w: runner lease or attempt counter is invalid", domain.ErrInvalid)
	}
	if !j.NextAttemptAt.IsZero() && now.Before(j.NextAttemptAt) {
		return fmt.Errorf("%w: runner job is not due", domain.ErrNotReady)
	}
	j.Status = Dispatching
	j.LeaseToken = token
	j.LeaseUntil = now.Add(lease).UTC()
	j.Attempts++
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RequireLease(token uuid.UUID, now time.Time) error {
	if err := j.checkTime(now); err != nil {
		return err
	}
	if j.Status != Dispatching || token == uuid.Nil || token != j.LeaseToken || !now.Before(j.LeaseUntil) {
		return fmt.Errorf("runner job: %w", domain.ErrLeaseLost)
	}
	return nil
}

func (j *Job) MarkDispatched(token uuid.UUID, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}
	if err := j.checkChange(now); err != nil {
		return err
	}
	j.Status = Dispatched
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.NextAttemptAt = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RetryAt(token uuid.UUID, next time.Time, maxAttempts int, errorCode string, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}
	if err := j.checkChange(now); err != nil {
		return err
	}
	if maxAttempts < 1 || next.Before(now) || !safeCode.MatchString(errorCode) {
		return fmt.Errorf("%w: runner retry requires a future schedule and safe error code", domain.ErrInvalid)
	}
	j.Status = Retry
	j.NextAttemptAt = next.UTC()
	if j.Attempts >= maxAttempts {
		j.Status = Failed
		j.NextAttemptAt = time.Time{}
	}
	j.LastErrorCode = errorCode
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RecoverExpired(next time.Time, maxAttempts int, now time.Time) error {
	if err := j.checkChange(now); err != nil {
		return err
	}
	if j.Status != Dispatching || j.LeaseToken == uuid.Nil || now.Before(j.LeaseUntil) {
		return fmt.Errorf("recover runner job: %w", domain.ErrLeaseLost)
	}
	if maxAttempts < 1 || next.Before(now) {
		return fmt.Errorf("%w: runner recovery schedule is invalid", domain.ErrInvalid)
	}
	j.Status = Retry
	j.NextAttemptAt = next.UTC()
	if j.Attempts >= maxAttempts {
		j.Status = Failed
		j.NextAttemptAt = time.Time{}
	}
	j.LastErrorCode = "LEASE_EXPIRED"
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) ExpectVersion(expected int64) error {
	if j == nil || expected < 1 || j.Version != expected {
		return fmt.Errorf("%w: runner job version differs", domain.ErrVersionConflict)
	}
	return nil
}

func (j *Job) checkTime(now time.Time) error {
	if j == nil || j.SubmissionID == uuid.Nil || now.IsZero() || now.Before(j.UpdatedAt) || j.Version < 1 {
		return fmt.Errorf("%w: invalid runner job change time or version", domain.ErrInvalid)
	}
	return nil
}

func (j *Job) checkChange(now time.Time) error {
	if err := j.checkTime(now); err != nil {
		return err
	}
	if j.Version == math.MaxInt64 {
		return fmt.Errorf("%w: runner job version overflow", domain.ErrInvalid)
	}
	return nil
}
