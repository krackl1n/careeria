package offer

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.JobOffer, expected int64) error {
	if entity == nil || expected < 1 {
		return fmt.Errorf("offer.Update: %w", repository.ErrInvalid)
	}
	if entity.Version-1 != expected {
		return fmt.Errorf("offer.Update: %w", domain.ErrVersionConflict)
	}
	const query = `
UPDATE public.job_offers
SET compensation=$3,currency=$4,grade=$5,status=$6,expires_at=$7,version=$8,updated_at=$10
WHERE id=$1 AND application_id=$2 AND created_at=$9 AND version=$11
`
	tag, err := r.client.Executor(ctx).Exec(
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
		expected,
	)
	if err != nil {
		return databaseErrors.Translate("offer.Update", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("offer.Update: %w", domain.ErrVersionConflict)
	}
	return nil
}
