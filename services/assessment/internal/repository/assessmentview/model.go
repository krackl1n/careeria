package assessmentview

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	TemplateID     uuid.UUID
	Title          string
	AssessmentType string
	TimeLimit      int
	Threshold      uint32

	ID                uuid.UUID
	RevisionID        uuid.UUID
	CandidateID       uuid.UUID
	ApplicationID     uuid.UUID
	Status            string
	ValidUntil        time.Time
	StartedAt         pgtype.Timestamptz
	ExpiresAt         pgtype.Timestamptz
	SubmittedAt       pgtype.Timestamptz
	FinalScore        pgtype.Int4
	Passed            pgtype.Bool
	AlgorithmVersion  pgtype.Text
	EvaluationVersion pgtype.Int8
	EvaluatedAt       pgtype.Timestamptz
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Reviewers         []uuid.UUID
	SubmissionIDs     []uuid.UUID
	ReviewIDs         []uuid.UUID
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.RevisionID,
		&m.CandidateID,
		&m.ApplicationID,
		&m.Status,
		&m.ValidUntil,
		&m.StartedAt,
		&m.ExpiresAt,
		&m.SubmittedAt,
		&m.FinalScore,
		&m.Passed,
		&m.AlgorithmVersion,
		&m.EvaluationVersion,
		&m.EvaluatedAt,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.Reviewers,
		&m.SubmissionIDs,
		&m.ReviewIDs,
		&m.TemplateID,
		&m.Title,
		&m.AssessmentType,
		&m.TimeLimit,
		&m.Threshold,
	)

	return m, err
}
