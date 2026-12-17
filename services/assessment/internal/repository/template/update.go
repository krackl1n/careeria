package template

import (
	"context"
	"fmt"

	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Template, expected int64) error {
	if err := repository.RequireTransaction(ctx, "template.Update"); err != nil {
		return err
	}

	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("template.Update: %w", repository.ErrInvalid)
	}

	const query = `
UPDATE public.assessment_templates
SET title=$1,
    last_revision_ordinal=$2,
    version=$3,
    updated_at=$4
WHERE id=$5
  AND company_id=$6
  AND created_at=$7
  AND version=$8
  AND updated_at<=$4
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query,
		entity.Title,
		entity.LastRevisionOrdinal,
		entity.Version,
		entity.UpdatedAt,
		entity.ID,
		entity.CompanyID,
		entity.CreatedAt,
		expected,
	)
	if err != nil {
		return repository.Errors.Translate("template.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("template.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
