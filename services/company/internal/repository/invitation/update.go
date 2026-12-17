package invitation

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/company/internal/domain"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Invitation, expected int64) error {
	if entity == nil || expected < 1 {
		return fmt.Errorf("invitation.Update: %w", repository.ErrInvalid)
	}

	if entity.Version-1 != expected {
		return fmt.Errorf("invitation.Update: %w", errorsdomain.ErrVersionConflict)
	}

	const query = `
UPDATE public.company_invitations
SET status = $9,
    accepted_at = $10,
    version = $11,
    updated_at = $12
WHERE id = $1
  AND company_id = $2
  AND invitee_identity_id = $3
  AND proposed_role = $4
  AND invited_by = $5
  AND expires_at = $6
  AND created_at = $7
  AND version = $8
`

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.CompanyID,
		entity.InviteeIdentityID,
		string(entity.ProposedRole),
		entity.InvitedBy,
		entity.ExpiresAt,
		entity.CreatedAt,
		expected,
		string(entity.Status),
		postgres.OptionalTime(entity.AcceptedAt),
		entity.Version,
		entity.UpdatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("invitation.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("invitation.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
