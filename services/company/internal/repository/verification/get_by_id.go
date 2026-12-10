package verification

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, companyID, id uuid.UUID) (*domain.Request, error) {
	const query = `
SELECT
 id,
 company_id,
 submitted_by,
 ordinal,
 status,
 submitted_legal_name,
 submitted_registration_country,
 submitted_registration_number,
 submitted_at,
 decided_by,
 decided_at,
 decision_reason,
 version
FROM public.verification_requests
WHERE company_id = $1 AND id = $2
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("verification.GetByID", err)
	}

	return toDomain(m), nil
}
