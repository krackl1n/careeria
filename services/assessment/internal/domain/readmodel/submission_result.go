package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type SubmissionResult struct {
	ID        uuid.UUID
	SessionID uuid.UUID
	TaskID    uuid.UUID
	Language  string
	Status    submission.Status
	Metrics   submission.Metrics
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func SubmissionView(s *submission.Submission) SubmissionResult {
	return SubmissionResult{
		ID:        s.ID,
		SessionID: s.SessionID,
		TaskID:    s.TaskID,
		Language:  s.Language,
		Status:    s.Status,
		Metrics:   s.Metrics,
		Version:   s.Version,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
