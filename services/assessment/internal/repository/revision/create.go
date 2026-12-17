package revision

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Revision, requestID uuid.UUID, requestHash string) error {
	if err := repository.RequireTransaction(ctx, "revision.Create"); err != nil {
		return err
	}

	if entity == nil || entity.Status != domain.Draft || entity.Version != 1 {
		return fmt.Errorf("revision.Create: %w", repository.ErrInvalid)
	}

	if err := repository.ValidateCreation(requestID, requestHash); err != nil {
		return err
	}

	m, err := fromDomain(entity)
	if err != nil {
		return err
	}

	const query = `
INSERT INTO public.template_revisions(
    id,
    template_id,
    ordinal,
    assessment_type,
    scoring_kind,
    algorithm_version,
    automatic_weight,
    manual_weight,
    time_limit_minutes,
    passing_threshold,
    status,
    version,
    created_at,
    updated_at,
    published_at,
    create_request_id,
    create_request_hash
) VALUES(
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16,
    $17
)
`
	_, err = r.client.Executor(ctx).Exec(ctx, query,
		m.ID,
		m.TemplateID,
		m.Ordinal,
		m.AssessmentType,
		m.ScoringKind,
		m.AlgorithmVersion,
		m.AutomaticWeight,
		m.ManualWeight,
		m.TimeLimit,
		m.Threshold,
		m.Status,
		m.Version,
		m.CreatedAt,
		m.UpdatedAt,
		m.PublishedAt,
		requestID,
		requestHash,
	)
	if err != nil {
		return repository.Errors.Translate("revision.Create", err)
	}

	return r.replaceChildren(ctx, entity)
}
