package company

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	const query = `
SELECT
 id,
 name,
 legal_name,
 registration_country,
 registration_number,
 description,
 website_url,
 lifecycle,
 blocked_at,
 blocked_by,
 block_reason,
 version,
 created_at,
 updated_at
FROM public.companies
WHERE id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("company.GetByID", err)
	}

	return toDomain(m), nil
}
