package attachmentcleanup

import (
	"fmt"
	"math"
	"regexp"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

var safeCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

type Job struct {
	ID                 uuid.UUID
	FileID             uuid.UUID
	MessageID          uuid.UUID
	BindingID          uuid.UUID
	BindOperationID    uuid.UUID
	ReleaseOperationID uuid.UUID
	Reason             string
	State              State
	Attempts           int
	NotBefore          time.Time
	NextAttemptAt      time.Time
	LeaseToken         uuid.UUID
	LeaseUntil         time.Time
	LastErrorCode      string
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func New(
	id, messageID, fileID, bindingID, bindOperationID, operationID uuid.UUID,
	reason string,
	notBefore, now time.Time,
) (*Job, error) {
	if id == uuid.Nil || fileID == uuid.Nil || messageID == uuid.Nil || bindingID == uuid.Nil || bindOperationID == uuid.Nil || operationID == uuid.Nil || now.IsZero() || notBefore.IsZero() || notBefore.Before(now) {
		return nil, fmt.Errorf("%w: invalid cleanup identity or schedule", domain.ErrInvalid)
	}

	if err := validateCode(reason); err != nil {
		return nil, err
	}

	return &Job{
		ID:                 id,
		FileID:             fileID,
		MessageID:          messageID,
		BindingID:          bindingID,
		BindOperationID:    bindOperationID,
		ReleaseOperationID: operationID,
		Reason:             reason,
		State:              Pending,
		NotBefore:          notBefore.UTC(),
		Version:            1,
		CreatedAt:          now.UTC(),
		UpdatedAt:          now.UTC(),
	}, nil
}

func (j *Job) ExpectVersion(expected int64) error {
	if expected < 1 || j.Version != expected {
		return fmt.Errorf("%w: cleanup version differs", domain.ErrConflict)
	}

	return nil
}

func (j *Job) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(j.UpdatedAt) || j.Version < 1 || j.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid cleanup change time or version", domain.ErrInvalid)
	}

	return nil
}

func (j *Job) Claim(token uuid.UUID, lease time.Duration, now time.Time) error {
	if j.State != Pending && j.State != Retry {
		return fmt.Errorf("%w: cleanup job is not pending", domain.ErrState)
	}

	if err := j.checkChange(now); err != nil {
		return err
	}

	if token == uuid.Nil || lease <= 0 || j.Attempts == math.MaxInt32 {
		return fmt.Errorf("%w: invalid cleanup lease or attempt counter", domain.ErrInvalid)
	}

	if now.Before(j.NotBefore) || (!j.NextAttemptAt.IsZero() && now.Before(j.NextAttemptAt)) {
		return fmt.Errorf("%w: cleanup is not due", domain.ErrState)
	}

	j.State = Processing
	j.Attempts++
	j.LeaseToken = token
	j.LeaseUntil = now.Add(lease).UTC()
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RequireLease(token uuid.UUID, now time.Time) error {
	if j.State != Processing || token == uuid.Nil || token != j.LeaseToken || !now.Before(j.LeaseUntil) {
		return domain.ErrLeaseLost
	}

	return j.checkChange(now)
}

func (j *Job) Succeed(token uuid.UUID, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}

	j.State = Succeeded
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.NextAttemptAt = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RetryAfter(token uuid.UUID, safeCode string, next time.Time, maxAttempts int, now time.Time) error {
	if err := j.RequireLease(token, now); err != nil {
		return err
	}

	if err := validateCode(safeCode); err != nil {
		return err
	}

	if maxAttempts < 1 || next.Before(now) || next.Before(j.NotBefore) {
		return fmt.Errorf("%w: invalid cleanup retry policy", domain.ErrInvalid)
	}

	j.State = Retry
	j.NextAttemptAt = next.UTC()
	if j.Attempts >= maxAttempts {
		j.State = Failed
		j.NextAttemptAt = time.Time{}
	}

	j.LastErrorCode = safeCode
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func (j *Job) RecoverExpired(next time.Time, maxAttempts int, now time.Time) error {
	if j.State != Processing || j.LeaseToken == uuid.Nil || now.Before(j.LeaseUntil) {
		return domain.ErrLeaseLost
	}

	if err := j.checkChange(now); err != nil {
		return err
	}

	if maxAttempts < 1 || next.Before(now) || next.Before(j.NotBefore) {
		return fmt.Errorf("%w: invalid cleanup recovery policy", domain.ErrInvalid)
	}

	j.State = Retry
	j.NextAttemptAt = next.UTC()
	if j.Attempts >= maxAttempts {
		j.State = Failed
		j.NextAttemptAt = time.Time{}
	}

	j.LastErrorCode = "LEASE_EXPIRED"
	j.LeaseToken = uuid.Nil
	j.LeaseUntil = time.Time{}
	j.Version++
	j.UpdatedAt = now.UTC()
	return nil
}

func validateCode(value string) error {
	if !safeCode.MatchString(value) {
		return fmt.Errorf("%w: safe attachment cleanup code is required", domain.ErrInvalid)
	}

	return nil
}
