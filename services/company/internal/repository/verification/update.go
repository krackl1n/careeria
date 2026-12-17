package verification

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/company/internal/domain"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Request, expected int64) error {
	if entity == nil || expected < 1 {
		return fmt.Errorf("verification.Update: %w", repository.ErrInvalid)
	}

	if entity.Version-1 != expected {
		return fmt.Errorf("verification.Update: %w", errorsdomain.ErrVersionConflict)
	}

	const query = `
UPDATE public.verification_requests
SET status = $10,
    decided_by = $11,
    decided_at = $12,
    decision_reason = NULLIF($13,''),
    version = $14
WHERE id = $1
  AND company_id = $2
  AND submitted_by = $3
  AND ordinal = $4
  AND submitted_legal_name = $5
  AND submitted_registration_country = $6
  AND submitted_registration_number = $7
  AND submitted_at = $8
  AND version = $9
`

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CompanyID,
		entity.SubmittedBy,
		entity.Ordinal,
		entity.SubmittedRegistration.LegalName,
		entity.SubmittedRegistration.Country,
		entity.SubmittedRegistration.Number,
		entity.SubmittedAt,
		expected,
		string(entity.Status),
		postgres.OptionalUUID(entity.DecidedBy),
		postgres.OptionalTime(entity.DecidedAt),
		entity.DecisionReason,
		entity.Version,
	)
	if err != nil {
		return repository.Errors.Translate("verification.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("verification.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
