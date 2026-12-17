package invitation

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, companyID, id uuid.UUID) (*domain.Invitation, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("invitation.Lock: %w", repository.ErrTransactionRequired)
	}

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
WHERE company_id = $1 AND id = $2
FOR UPDATE
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("invitation.Lock", err)
	}

	return toDomain(m), nil
}
