package companyview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (readmodel.Company, error) {
	const query = `
SELECT
 c.id,
 c.name,
 c.legal_name,
 c.registration_country,
 c.registration_number,
 c.description,
 c.website_url,
 c.lifecycle,
 c.blocked_at,
 c.blocked_by,
 c.block_reason,
 c.version,
 c.created_at,
 c.updated_at,
 v.id,
 v.status,
 v.decided_at
FROM public.companies c
LEFT JOIN LATERAL (
 SELECT id, status, decided_at
 FROM public.verification_requests
 WHERE company_id = c.id
 ORDER BY ordinal DESC
 LIMIT 1
) v ON true
WHERE c.id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return readmodel.Company{}, repository.Errors.Translate("companyview.GetByID", err)
	}

	return toDomain(m), nil
}
