package company

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Company, requestID uuid.UUID, requestHash string) error {
	if entity == nil || entity.Version != 1 || requestID == uuid.Nil || strings.TrimSpace(requestHash) == "" {
		return fmt.Errorf("company.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.companies (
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
    updated_at,
    create_request_id,
    create_request_hash
) VALUES (
    $1,
    $2,
    NULLIF($3,''),
    NULLIF($4,''),
    NULLIF($5,''),
    NULLIF($6,''),
    NULLIF($7,''),
    $8,
    $9,
    $10,
    NULLIF($11,''),
    $12,
    $13,
    $14,
    $15,
    $16
)
`

	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.Profile.Name,
		entity.Profile.Registration.LegalName,
		entity.Profile.Registration.Country,
		entity.Profile.Registration.Number,
		entity.Profile.Description,
		entity.Profile.WebsiteURL,
		string(entity.Lifecycle),
		postgres.OptionalTime(entity.BlockedAt),
		postgres.OptionalUUID(entity.BlockedBy),
		entity.BlockReason,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		requestHash,
	)
	return repository.Errors.Translate("company.Create", err)
}
