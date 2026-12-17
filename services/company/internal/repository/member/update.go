package member

import (
	"context"
	"fmt"

	errorsdomain "github.com/krackl1n/careeria/services/company/internal/domain"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Member, expected int64) error {
	if entity == nil || expected < 1 {
		return fmt.Errorf("member.Update: %w", repository.ErrInvalid)
	}

	if entity.Version-1 != expected {
		return fmt.Errorf("member.Update: %w", errorsdomain.ErrVersionConflict)
	}

	const query = `
UPDATE public.company_members
SET role = $6,
    status = $7,
    version = $8,
    updated_at = $9
WHERE id = $1
  AND company_id = $2
  AND identity_id = $3
  AND created_at = $4
  AND version = $5
`

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CompanyID,
		entity.IdentityID,
		entity.CreatedAt,
		expected,
		string(entity.Role),
		string(entity.Status),
		entity.Version,
		entity.UpdatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("member.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("member.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
