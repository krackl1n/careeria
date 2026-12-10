package member

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) CountActiveOwners(ctx context.Context, companyID uuid.UUID) (int, error) {
	const query = `
SELECT count(*)
FROM public.company_members
WHERE company_id = $1
  AND status = 'ACTIVE'
  AND role = 'OWNER'
`

	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, companyID).Scan(&count)
	return count, repository.Errors.Translate("member.CountActiveOwners", err)
}
