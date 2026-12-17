package invitation

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Invitation, requestID uuid.UUID, requestHash string) error {
	if entity == nil || entity.Version != 1 || requestID == uuid.Nil || strings.TrimSpace(requestHash) == "" {
		return fmt.Errorf("invitation.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.company_invitations (
    id,
    company_id,
    invitee_identity_id,
    proposed_role,
    status,
    invited_by,
    expires_at,
    accepted_at,
    version,
    created_at,
    updated_at,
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
    $12,
    $13
)
`

	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CompanyID,
		entity.InviteeIdentityID,
		string(entity.ProposedRole),
		string(entity.Status),
		entity.InvitedBy,
		entity.ExpiresAt,
		postgres.OptionalTime(entity.AcceptedAt),
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		requestHash,
	)
	return repository.Errors.Translate("invitation.Create", err)
}
