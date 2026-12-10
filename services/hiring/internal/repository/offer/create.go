package offer

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.JobOffer) error {
	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("offer.Create: %w", repository.ErrInvalid)
	}
	const query = `
INSERT INTO public.job_offers (
 id, application_id, compensation, currency, grade, status, expires_at, version, created_at, updated_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
`
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.ApplicationID,
		entity.Compensation,
		string(entity.Currency),
		entity.Grade,
		string(entity.Status),
		entity.ExpiresAt,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
	)
	if pg := postgres.AsPgError(err); pg != nil && pg.Code == "23505" && pg.ConstraintName == "ux_job_offers_active" {
		return fmt.Errorf("offer.Create: %w", domain.ErrActiveOfferExists)
	}
	return databaseErrors.Translate("offer.Create", err)
}
