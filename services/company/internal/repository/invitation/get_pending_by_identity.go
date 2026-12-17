package invitation

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetPendingByIdentity(ctx context.Context, companyID, identityID uuid.UUID) (*domain.Invitation, error) {
	const query = `
SELECT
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
 updated_at
FROM public.company_invitations
WHERE company_id = $1 AND invitee_identity_id = $2 AND status = 'PENDING'
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, identityID)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("invitation.GetPendingByIdentity", err)
	}

	return toDomain(m), nil
}
