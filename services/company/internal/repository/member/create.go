package member

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Member) error {
	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("member.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.company_members (
    id,
    company_id,
    identity_id,
    role,
    status,
    version,
    created_at,
    updated_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
`

	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CompanyID,
		entity.IdentityID,
		string(entity.Role),
		string(entity.Status),
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
	)
	return repository.Errors.Translate("member.Create", err)
}
