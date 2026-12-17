package job

import (
	"fmt"
	"maps"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

type Job struct {
	ID            uuid.UUID
	CreatedBy     uuid.UUID
	RecipientID   uuid.UUID
	RevisionID    uuid.UUID
	Parameters    content.Parameters
	Rendered      *content.Message
	Status        Status
	ScheduledAt   time.Time
	NextAttemptAt time.Time
	AttemptCount  int
	LeaseToken    uuid.UUID
	LeaseUntil    time.Time
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func New(id, createdBy, recipientID, revisionID uuid.UUID, parameters content.Parameters, scheduledAt, now time.Time) (*Job, error) {
	if id == uuid.Nil || recipientID == uuid.Nil || revisionID == uuid.Nil || scheduledAt.IsZero() || now.IsZero() {
		return nil, fmt.Errorf("%w: job identifiers and timestamps are required", domain.ErrInvalid)
	}
	return &Job{
		ID:          id,
		CreatedBy:   createdBy,
		RecipientID: recipientID,
		RevisionID:  revisionID,
		Parameters:  maps.Clone(parameters),
		Status:      Pending,
		ScheduledAt: scheduledAt.UTC(),
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (j *Job) ExpectVersion(expected int64) error {
	if expected < 1 || j.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", domain.ErrConflict, expected, j.Version)
	}
	return nil
}

func (j *Job) change(now time.Time) error {
	if now.IsZero() || now.Before(j.UpdatedAt) || j.Version < 1 || j.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid job change time or version", domain.ErrInvalid)
	}
	return nil
}

func (j *Job) Claim(token uuid.UUID, now time.Time, lease time.Duration) error {
	if err := j.change(now); err != nil {
		return err
	}
	if token == uuid.Nil || lease <= 0 {
		return fmt.Errorf("%w: lease token and positive duration are required", domain.ErrInvalid)
	}
	if (j.Status != Pending && j.Status != Retry) || now.Before(j.ScheduledAt) || (!j.NextAttemptAt.IsZero() && now.Before(j.NextAttemptAt)) {
		return fmt.Errorf("%w: job is not ready", domain.ErrState)
	}
	j.Status = Processing
	j.LeaseToken = token
	j.LeaseUntil = now.Add(lease).UTC()
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RequireLease(token uuid.UUID, now time.Time) error {
	if j.Status != Processing || token == uuid.Nil || j.LeaseToken != token || !now.Before(j.LeaseUntil) {
		return domain.ErrLeaseLost
	}
	return j.change(now)
}

func (j *Job) BeginAttempt(token uuid.UUID, message *content.Message, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}
	if j.AttemptCount == math.MaxInt32 {
		return fmt.Errorf("%w: attempt counter overflow", domain.ErrInvalid)
	}
	if j.Rendered == nil && message != nil {
		if err := message.Validate(); err != nil {
			return err
		}
		j.Rendered = &content.Message{Subject: message.Subject, Body: message.Body}
	}
	j.AttemptCount++
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) Succeed(token uuid.UUID, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}
	if j.Rendered == nil {
		return fmt.Errorf("%w: rendered content is required", domain.ErrState)
	}
	j.Status = Succeeded
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.NextAttemptAt = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) Fail(token uuid.UUID, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}
	j.Status = Failed
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.NextAttemptAt = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) Recover(now time.Time, next time.Time, maxAttempts int) error {
	if err := j.change(now); err != nil {
		return err
	}
	if j.Status != Processing || j.LeaseToken == uuid.Nil || now.Before(j.LeaseUntil) {
		return domain.ErrLeaseLost
	}
	return j.reschedule(now, next, maxAttempts)
}

func (j *Job) RetryDelivery(token uuid.UUID, now, next time.Time, maxAttempts int) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}
	return j.reschedule(now, next, maxAttempts)
}

func (j *Job) reschedule(now, next time.Time, maxAttempts int) error {
	if maxAttempts < 1 || next.Before(now) {
		return fmt.Errorf("%w: invalid retry policy", domain.ErrInvalid)
	}
	j.Status = Retry
	j.NextAttemptAt = next.UTC()
	if j.AttemptCount >= maxAttempts {
		j.Status = Failed
		j.NextAttemptAt = time.Time{}
	}
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) Cancel(now time.Time) error {
	if err := j.change(now); err != nil {
		return err
	}
	if j.Status == Processing {
		return fmt.Errorf("%w: delivery is already processing", domain.ErrConflict)
	}
	if j.Status != Pending && j.Status != Retry {
		return fmt.Errorf("%w: only pending or retry jobs can be cancelled", domain.ErrState)
	}
	j.Status = Cancelled
	j.NextAttemptAt = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}
