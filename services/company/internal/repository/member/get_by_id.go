package member

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, companyID, id uuid.UUID) (*domain.Member, error) {
	const query = `
SELECT
 id,
 company_id,
 identity_id,
 role,
 status,
 version,
 created_at,
 updated_at
FROM public.company_members
WHERE company_id = $1 AND id = $2
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("member.GetByID", err)
	}

	return toDomain(m), nil
}
