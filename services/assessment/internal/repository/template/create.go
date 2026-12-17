package template

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Template, requestID uuid.UUID, requestHash string) error {
	if err := repository.RequireTransaction(ctx, "template.Create"); err != nil {
		return err
	}

	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("template.Create: %w", repository.ErrInvalid)
	}

	if err := repository.ValidateCreation(requestID, requestHash); err != nil {
		return err
	}

	const query = `
INSERT INTO public.assessment_templates (
    id,
    company_id,
    title,
    last_revision_ordinal,
    version,
    created_at,
    updated_at,
    create_request_id,
    create_request_hash
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9
)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query,
		entity.ID,
		entity.CompanyID,
		entity.Title,
		entity.LastRevisionOrdinal,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		requestHash,
	)
	if err != nil {
		return repository.Errors.Translate("template.Create", err)
	}

	return nil
}
