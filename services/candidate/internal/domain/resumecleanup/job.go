package resumecleanup

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
)

type Job struct {
	ID                uuid.UUID
	Version           int64
	ResumeVersionID   uuid.UUID
	OperationID       uuid.UUID
	UploadOperationID uuid.UUID
	FileID            *uuid.UUID
	Reason            string
	Status            Status
	Attempts          int
	NextAttemptAt     *time.Time
	LeaseToken        *uuid.UUID
	LeaseUntil        *time.Time
	LastError         *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Status string

const (
	Pending    Status = "PENDING"
	Processing Status = "PROCESSING"
	Done       Status = "DONE"
)

var statuses = map[Status]struct{}{
	Pending:    {},
	Processing: {},
	Done:       {},
}

func (status Status) Valid() bool { _, ok := statuses[status]; return ok }

func New(id, versionID, operationID, uploadOperationID uuid.UUID, fileID *uuid.UUID, reason string, now time.Time) (*Job, error) {
	if id == uuid.Nil || versionID == uuid.Nil || operationID == uuid.Nil || uploadOperationID == uuid.Nil || strings.TrimSpace(reason) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: cleanup identity, reason and creation time are required", domain.ErrInvalid)
	}
	j := &Job{
		ID:                id,
		Version:           1,
		ResumeVersionID:   versionID,
		OperationID:       operationID,
		UploadOperationID: uploadOperationID,
		Reason:            reason,
		Status:            Pending,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if fileID != nil {
		if *fileID == uuid.Nil {
			return nil, fmt.Errorf("%w: cleanup file identifier is empty", domain.ErrInvalid)
		}
		id := *fileID
		j.FileID = &id
	}
	return j, nil
}

func (j *Job) Schedule(fileID *uuid.UUID, now time.Time) error {
	if err := j.checkTime(now); err != nil {
		return err
	}
	if fileID != nil {
		if *fileID == uuid.Nil {
			return fmt.Errorf("%w: cleanup file identifier is empty", domain.ErrInvalid)
		}
		if j.FileID != nil && *j.FileID != *fileID {
			return fmt.Errorf("%w: cleanup file binding changed", domain.ErrConflict)
		}
		id := *fileID
		j.FileID = &id
	}
	if j.Status == Done {
		j.Status = Pending
	}
	j.advance(now)
	return nil
}

func (j *Job) Claim(token uuid.UUID, now time.Time, lease time.Duration) error {
	if err := j.checkTime(now); err != nil {
		return err
	}
	if token == uuid.Nil || lease <= 0 {
		return fmt.Errorf("%w: cleanup lease and token are required", domain.ErrInvalid)
	}
	if j.Status == Done {
		return fmt.Errorf("%w: completed cleanup cannot be claimed", domain.ErrState)
	}
	if (j.Status == Pending && j.NextAttemptAt != nil && j.NextAttemptAt.After(now)) || (j.Status == Processing && (j.LeaseUntil == nil || j.LeaseUntil.After(now))) {
		return fmt.Errorf("%w: cleanup is not claimable yet", domain.ErrConflict)
	}
	j.Status = Processing
	j.Attempts++
	j.LeaseToken = &token
	until := now.Add(lease)
	j.LeaseUntil = &until
	j.advance(now)
	return nil
}

func (j *Job) Complete(token uuid.UUID, now time.Time) error {
	if err := j.checkLease(token, now); err != nil {
		return err
	}
	j.Status = Done
	j.LeaseToken = nil
	j.LeaseUntil = nil
	j.NextAttemptAt = nil
	j.LastError = nil
	j.advance(now)
	return nil
}

func (j *Job) Retry(token uuid.UUID, now, next time.Time, code string) error {
	if err := j.checkLease(token, now); err != nil {
		return err
	}
	if next.Before(now) || code == "" || len(code) > 64 {
		return fmt.Errorf("%w: invalid cleanup retry time or reason", domain.ErrInvalid)
	}
	for _, c := range code {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return fmt.Errorf("%w: invalid cleanup retry code", domain.ErrInvalid)
		}
	}
	j.Status = Pending
	j.LeaseToken = nil
	j.LeaseUntil = nil
	j.NextAttemptAt = &next
	j.LastError = &code
	j.advance(now)
	return nil
}

func (j *Job) checkTime(now time.Time) error {
	if !j.Status.Valid() || now.IsZero() || now.Before(j.UpdatedAt) || j.Version < 1 || j.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid cleanup modification time or version", domain.ErrInvalid)
	}
	return nil
}

func (j *Job) checkLease(token uuid.UUID, now time.Time) error {
	if err := j.checkTime(now); err != nil {
		return err
	}
	if token == uuid.Nil || j.Status != Processing || j.LeaseToken == nil || *j.LeaseToken != token || j.LeaseUntil == nil || !j.LeaseUntil.After(now) {
		return fmt.Errorf("%w: stale or expired cleanup lease", domain.ErrConflict)
	}
	return nil
}

func (j *Job) advance(now time.Time) { j.Version++; j.UpdatedAt = now }

type Binding struct {
	ResumeVersionID   uuid.UUID
	UploadOperationID uuid.UUID
	CandidateID       uuid.UUID
	IdentityID        uuid.UUID
}

func (j *Job) ReleaseFile(binding Binding, o resumefile.Observation) (bool, error) {
	if binding.ResumeVersionID != j.ResumeVersionID || binding.UploadOperationID != j.UploadOperationID {
		return false, fmt.Errorf("%w: cleanup upload binding changed", domain.ErrDependency)
	}
	if !o.Resolved {
		return false, fmt.Errorf("%w: file existence is unresolved", domain.ErrDependency)
	}
	if !o.Exists {
		return false, nil
	}
	if o.OperationID != binding.UploadOperationID || o.ResumeVersionID != binding.ResumeVersionID || o.CandidateID != binding.CandidateID || o.IdentityID != binding.IdentityID || o.Purpose != resumefile.Purpose || o.FileID == uuid.Nil {
		return false, fmt.Errorf("%w: file observation does not match cleanup binding", domain.ErrDependency)
	}
	if j.FileID != nil && *j.FileID != o.FileID {
		return false, fmt.Errorf("%w: cleanup file identity changed", domain.ErrDependency)
	}
	return true, nil
}
