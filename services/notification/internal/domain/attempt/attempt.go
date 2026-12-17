package attempt

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Status string

const (
	Started   Status = "STARTED"
	Succeeded Status = "SUCCEEDED"
	Failed    Status = "FAILED"
	Unknown   Status = "UNKNOWN"
)

type Attempt struct {
	ID                uuid.UUID
	JobID             uuid.UUID
	Ordinal           int
	LeaseToken        uuid.UUID
	Status            Status
	ProviderMessageID string
	ErrorClass        string
	StartedAt         time.Time
	FinishedAt        time.Time
}

func New(id, jobID, token uuid.UUID, ordinal int, now time.Time) (*Attempt, error) {
	if id == uuid.Nil || jobID == uuid.Nil || token == uuid.Nil || ordinal < 1 || now.IsZero() {
		return nil, fmt.Errorf("%w: invalid delivery attempt", domain.ErrInvalid)
	}
	return &Attempt{ID: id, JobID: jobID, Ordinal: ordinal, LeaseToken: token, Status: Started, StartedAt: now.UTC()}, nil
}

func (a *Attempt) Complete(status Status, messageID, errorClass string, now time.Time) error {
	if a.Status != Started {
		return fmt.Errorf("%w: attempt is already finished", domain.ErrState)
	}
	if status != Succeeded && status != Failed && status != Unknown {
		return fmt.Errorf("%w: invalid attempt outcome", domain.ErrInvalid)
	}
	if now.IsZero() || now.Before(a.StartedAt) {
		return fmt.Errorf("%w: invalid attempt completion time", domain.ErrInvalid)
	}
	a.Status = status
	a.ProviderMessageID = messageID
	a.ErrorClass = errorClass
	a.FinishedAt = now.UTC()
	return nil
}
