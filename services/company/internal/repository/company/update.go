package company

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/company/internal/domain"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Company, expected int64) error {
	if entity == nil || expected < 1 {
		return fmt.Errorf("company.Update: %w", repository.ErrInvalid)
	}

	if entity.Version-1 != expected {
		return fmt.Errorf("company.Update: %w", errorsdomain.ErrVersionConflict)
	}

	const query = `
UPDATE public.companies
SET name = $4,
    legal_name = NULLIF($5,''),
    registration_country = NULLIF($6,''),
    registration_number = NULLIF($7,''),
    description = NULLIF($8,''),
    website_url = NULLIF($9,''),
    lifecycle = $10,
    blocked_at = $11,
    blocked_by = $12,
    block_reason = NULLIF($13,''),
    version = $14,
    updated_at = $15
WHERE id = $1
  AND created_at = $2
  AND version = $3
`

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CreatedAt,
		expected,
		entity.Profile.Name,
		entity.Profile.Registration.LegalName,
		entity.Profile.Registration.Country,
		entity.Profile.Registration.Number,
		entity.Profile.Description,
		entity.Profile.WebsiteURL,
		string(entity.Lifecycle),
		postgres.OptionalTime(entity.BlockedAt),
		postgres.OptionalUUID(entity.BlockedBy),
		entity.BlockReason,
		entity.Version,
		entity.UpdatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("company.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("company.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
