package revision

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func toDomain(m row, criteria []grading.Criterion, tasks []task.Task) (*domain.Revision, error) {
	var policy grading.Policy

	var err error
	if m.ScoringKind.Valid {
		switch grading.Kind(m.ScoringKind.String) {
		case grading.StrictAuto:
			policy, err = grading.NewStrictAuto(m.AlgorithmVersion.String)
		case grading.Weighted:
			policy, err = grading.NewWeighted(m.AlgorithmVersion.String, score.Percentage(m.AutomaticWeight.Int32), score.Percentage(m.ManualWeight.Int32), criteria)
		case grading.LiveCodingRubric:
			policy, err = grading.NewLiveCodingRubric(m.AlgorithmVersion.String, criteria)
		default:
			return nil, fmt.Errorf("revision scoring kind: %w", repository.ErrInvalid)
		}
		if err != nil {
			return nil, fmt.Errorf("revision scoring policy: %w", repository.ErrInvalid)
		}
	}

	config := domain.Configuration{
		AssessmentType:      assessmenttype.Type(m.AssessmentType.String),
		ScoringPolicy:       policy,
		TimeLimit:           time.Duration(m.TimeLimit.Int32) * time.Minute,
		PassingThreshold:    score.Percentage(m.Threshold.Int32),
		HasPassingThreshold: m.Threshold.Valid,
	}
	if err := config.ValidateDraft(); err != nil {
		return nil, fmt.Errorf("revision configuration: %w", repository.ErrInvalid)
	}

	return &domain.Revision{
		ID:            m.ID,
		TemplateID:    m.TemplateID,
		Ordinal:       m.Ordinal,
		Configuration: config,
		Tasks:         tasks,
		Status:        domain.Status(m.Status),
		Version:       m.Version,
		CreatedAt:     m.CreatedAt.UTC(),
		UpdatedAt:     m.UpdatedAt.UTC(),
		PublishedAt:   m.PublishedAt.Time.UTC(),
	}, nil
}

func fromDomain(e *domain.Revision) (row, error) {
	if e == nil {
		return row{}, fmt.Errorf("revision encode: %w", repository.ErrInvalid)
	}

	if err := e.Configuration.ValidateDraft(); err != nil {
		return row{}, fmt.Errorf("revision configuration encode: %w", repository.ErrInvalid)
	}

	m := row{
		ID:          e.ID,
		TemplateID:  e.TemplateID,
		Ordinal:     e.Ordinal,
		Status:      string(e.Status),
		Version:     e.Version,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
		PublishedAt: pgtype.Timestamptz{Time: e.PublishedAt, Valid: !e.PublishedAt.IsZero()},
	}
	c := e.Configuration
	m.AssessmentType = pgtype.Text{String: string(c.AssessmentType), Valid: c.AssessmentType != ""}
	m.TimeLimit = pgtype.Int4{Int32: int32(c.TimeLimit / time.Minute), Valid: c.TimeLimit != 0}
	m.Threshold = pgtype.Int4{Int32: int32(c.PassingThreshold), Valid: c.HasPassingThreshold}
	if p := c.ScoringPolicy; p.Configured() {
		m.ScoringKind = pgtype.Text{String: string(p.Kind()), Valid: true}
		m.AlgorithmVersion = pgtype.Text{String: p.AlgorithmVersion(), Valid: true}
		m.AutomaticWeight = pgtype.Int4{Int32: int32(p.AutomaticWeight()), Valid: true}
		m.ManualWeight = pgtype.Int4{Int32: int32(p.ManualWeight()), Valid: true}
	}

	return m, nil
}
