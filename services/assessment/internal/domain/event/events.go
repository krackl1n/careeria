package event

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

type AssessmentTemplateCreated struct {
	TemplateID uuid.UUID `json:"template_id"`
	CompanyID  uuid.UUID `json:"company_id"`
	Version    int64     `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
}

type TemplateRevisionCreated struct {
	RevisionID uuid.UUID `json:"revision_id"`
	TemplateID uuid.UUID `json:"template_id"`
	Ordinal    uint32    `json:"ordinal"`
	Version    int64     `json:"version"`
}

type TemplateRevisionUpdated struct {
	RevisionID uuid.UUID `json:"revision_id"`
	TemplateID uuid.UUID `json:"template_id"`
	Version    int64     `json:"version"`
}

type TemplateRevisionPublished struct {
	RevisionID       uuid.UUID `json:"revision_id"`
	TemplateID       uuid.UUID `json:"template_id"`
	AlgorithmVersion string    `json:"algorithm_version"`
	Version          int64     `json:"version"`
	PublishedAt      time.Time `json:"published_at"`
}

type AssessmentAssigned struct {
	SessionID     uuid.UUID `json:"session_id"`
	RevisionID    uuid.UUID `json:"revision_id"`
	CandidateID   uuid.UUID `json:"candidate_id"`
	ApplicationID uuid.UUID `json:"application_id"`
	Version       int64     `json:"version"`
	ValidUntil    time.Time `json:"valid_until"`
}

type AssessmentStarted struct {
	SessionID uuid.UUID `json:"session_id"`
	Version   int64     `json:"version"`
	StartedAt time.Time `json:"started_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type TaskSolutionSubmitted struct {
	SessionID    uuid.UUID `json:"session_id"`
	SubmissionID uuid.UUID `json:"submission_id"`
	TaskID       uuid.UUID `json:"task_id"`
	Version      int64     `json:"version"`
}

type TaskSubmissionCompleted struct {
	SessionID    uuid.UUID `json:"session_id"`
	SubmissionID uuid.UUID `json:"submission_id"`
	Version      int64     `json:"version"`
}

type AssessmentSubmitted struct {
	SessionID   uuid.UUID `json:"session_id"`
	Version     int64     `json:"version"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type ManualReviewSubmitted struct {
	SessionID          uuid.UUID `json:"session_id"`
	ReviewID           uuid.UUID `json:"review_id"`
	ReviewerIdentityID uuid.UUID `json:"reviewer_identity_id"`
	Version            int64     `json:"version"`
}

type AssessmentCompleted struct {
	SessionID        uuid.UUID        `json:"session_id"`
	RevisionID       uuid.UUID        `json:"revision_id"`
	CandidateID      uuid.UUID        `json:"candidate_id"`
	ApplicationID    uuid.UUID        `json:"application_id"`
	ScoreBasisPoints score.Percentage `json:"score_basis_points"`
	IsPassed         bool             `json:"is_passed"`
	AlgorithmVersion string           `json:"algorithm_version"`
	Version          int64            `json:"version"`
	EvaluatedAt      time.Time        `json:"evaluated_at"`
}

type AssessmentExpired struct {
	SessionID     uuid.UUID `json:"session_id"`
	CandidateID   uuid.UUID `json:"candidate_id"`
	ApplicationID uuid.UUID `json:"application_id"`
	Version       int64     `json:"version"`
	ExpiredAt     time.Time `json:"expired_at"`
}

type AssessmentTemplateUpdated struct {
	TemplateID uuid.UUID `json:"template_id"`
	CompanyID  uuid.UUID `json:"company_id"`
	Version    int64     `json:"version"`
}
