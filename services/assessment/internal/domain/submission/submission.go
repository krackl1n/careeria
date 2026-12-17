package submission

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type Submission struct {
	ID                uuid.UUID
	RevisionID        uuid.UUID
	SessionID         uuid.UUID
	TaskID            uuid.UUID
	Language          string
	SourceCode        string
	Status            Status
	RunnerOperationID uuid.UUID
	Metrics           Metrics
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func New(id, operationID uuid.UUID, current *session.Session, source *revision.Revision, taskID uuid.UUID, language, sourceCode string, now time.Time) (*Submission, error) {
	if id == uuid.Nil || operationID == uuid.Nil || taskID == uuid.Nil || sourceCode == "" {
		return nil, fmt.Errorf("%w: submission identifiers and source code are required", domain.ErrInvalid)
	}
	if err := current.RequireSubmissionWindow(now); err != nil {
		return nil, fmt.Errorf("accept solution: %w", err)
	}
	if err := current.RequireRevision(source); err != nil {
		return nil, fmt.Errorf("accept solution revision: %w", err)
	}
	item, err := source.Task(taskID)
	if err != nil {
		return nil, err
	}
	if err := item.RequireLanguage(language); err != nil {
		return nil, err
	}
	return &Submission{
		ID:                id,
		RevisionID:        source.ID,
		SessionID:         current.ID,
		TaskID:            taskID,
		Language:          language,
		SourceCode:        sourceCode,
		Status:            Pending,
		RunnerOperationID: operationID,
		Version:           1,
		CreatedAt:         now.UTC(),
		UpdatedAt:         now.UTC(),
	}, nil
}

func (s *Submission) MarkRunning(operationID uuid.UUID, now time.Time) error {
	if err := s.checkTime(now); err != nil {
		return err
	}
	if operationID == uuid.Nil || operationID != s.RunnerOperationID {
		return fmt.Errorf("start execution: %w", domain.ErrOperationMismatch)
	}
	if s.Status == Running || s.Status.Terminal() {
		return nil
	}
	if s.Status != Pending {
		return fmt.Errorf("%w: submission is not pending", domain.ErrState)
	}
	if s.Version == math.MaxInt64 {
		return fmt.Errorf("%w: submission version overflow", domain.ErrInvalid)
	}
	s.Status = Running
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Submission) Complete(operationID uuid.UUID, status Status, metrics Metrics, now time.Time) error {
	if err := s.checkTime(now); err != nil {
		return err
	}
	if operationID == uuid.Nil || operationID != s.RunnerOperationID {
		return fmt.Errorf("complete execution: %w", domain.ErrOperationMismatch)
	}
	if !status.Terminal() {
		return fmt.Errorf("%w: runner result must be terminal", domain.ErrInvalid)
	}
	if s.Status.Terminal() {
		if s.Status == status && s.Metrics == metrics {
			return nil
		}
		return fmt.Errorf("complete execution: %w", domain.ErrResultConflict)
	}
	if s.Status != Pending && s.Status != Running {
		return fmt.Errorf("%w: submission cannot accept a result", domain.ErrState)
	}
	if s.Version == math.MaxInt64 {
		return fmt.Errorf("%w: submission version overflow", domain.ErrInvalid)
	}
	s.Status = status
	s.Metrics = metrics
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Submission) ExpectVersion(expected int64) error {
	if s == nil || expected < 1 || s.Version != expected {
		return fmt.Errorf("%w: submission version differs", domain.ErrVersionConflict)
	}
	return nil
}

func (s *Submission) checkTime(now time.Time) error {
	if s == nil || s.ID == uuid.Nil || now.IsZero() || now.Before(s.UpdatedAt) || s.Version < 1 {
		return fmt.Errorf("%w: invalid submission change time or version", domain.ErrInvalid)
	}
	return nil
}
