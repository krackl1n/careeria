package offer

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
)

func (r *PostgresRepository) GetByApplicationID(ctx context.Context, id uuid.UUID) (*domain.JobOffer, error) {
	const query = `
SELECT id,
 application_id,
 compensation,
 currency,
 grade,
 status,
 expires_at,
 version,
 created_at,
 updated_at
FROM public.job_offers
WHERE application_id=$1
ORDER BY created_at DESC,id DESC
LIMIT 1
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	model, err := scan(source)
	if err != nil {
		return nil, databaseErrors.Translate("offer.GetByApplicationID", err)
	}
	return toDomain(model), nil
}
