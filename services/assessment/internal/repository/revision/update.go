package revision

import (
	"context"
	"fmt"

	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Revision, expected int64) error {
	if err := repository.RequireTransaction(ctx, "revision.Update"); err != nil {
		return err
	}

	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("revision.Update: %w", repository.ErrInvalid)
	}

	current, err := r.Lock(ctx, entity.TemplateID, entity.ID)
	if err != nil {
		return err
	}

	if current.Version != expected {
		return fmt.Errorf("revision.Update: %w", errorsdomain.ErrVersionConflict)
	}

	if current.Status != domain.Draft {
		return fmt.Errorf("revision.Update: %w", errorsdomain.ErrImmutable)
	}

	m, err := fromDomain(entity)
	if err != nil {
		return err
	}

	if err := r.replaceChildren(ctx, entity); err != nil {
		return err
	}

	const query = `
UPDATE public.template_revisions
SET assessment_type=$1,
    scoring_kind=$2,
    algorithm_version=$3,
    automatic_weight=$4,
    manual_weight=$5,
    time_limit_minutes=$6,
    passing_threshold=$7,
    status=$8,
    version=$9,
    updated_at=$10,
    published_at=$11
WHERE id=$12 AND template_id=$13 AND ordinal=$14 AND created_at=$15
  AND version=$16 AND status='DRAFT' AND updated_at<=$10
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query,
		m.AssessmentType,
		m.ScoringKind,
		m.AlgorithmVersion,
		m.AutomaticWeight,
		m.ManualWeight,
		m.TimeLimit,
		m.Threshold,
		m.Status,
		m.Version,
		m.UpdatedAt,
		m.PublishedAt,
		m.ID,
		m.TemplateID,
		m.Ordinal,
		m.CreatedAt,
		expected,
	)
	if err != nil {
		return repository.Errors.Translate("revision.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("revision.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
