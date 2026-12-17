package verification

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Request, requestID uuid.UUID, requestHash string) error {
	if entity == nil || entity.Version != 1 || requestID == uuid.Nil || strings.TrimSpace(requestHash) == "" {
		return fmt.Errorf("verification.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.verification_requests (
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
    version,
    create_request_id,
    create_request_hash
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    NULLIF($12,''),
    $13,
    $14,
    $15
)
`

	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CompanyID,
		entity.SubmittedBy,
		entity.Ordinal,
		string(entity.Status),
		entity.SubmittedRegistration.LegalName,
		entity.SubmittedRegistration.Country,
		entity.SubmittedRegistration.Number,
		entity.SubmittedAt,
		postgres.OptionalUUID(entity.DecidedBy),
		postgres.OptionalTime(entity.DecidedAt),
		entity.DecisionReason,
		entity.Version,
		requestID,
		requestHash,
	)
	return repository.Errors.Translate("verification.Create", err)
}
