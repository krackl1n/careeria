package member

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetByIdentity(ctx context.Context, companyID, identityID uuid.UUID) (*domain.Member, error) {
	const query = `
SELECT
 id,
 company_id,
 identity_id,
 role,
 status,
 version,
 created_at,
 updated_at
FROM public.company_members
WHERE company_id = $1 AND identity_id = $2
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, identityID)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("member.GetByIdentity", err)
	}

	return toDomain(m), nil
}

func (r *PostgresRepository) ListActiveByIdentity(ctx context.Context, actor uuid.UUID) ([]*domain.Member, error) {
	rows, err := r.client.Executor(ctx).Query(ctx, `SELECT m.id,m.company_id,m.identity_id,m.role,m.status,m.version,m.created_at,m.updated_at FROM public.company_members m JOIN public.companies c ON c.id=m.company_id WHERE m.identity_id=$1 AND m.status='ACTIVE' AND c.lifecycle='ACTIVE' ORDER BY m.created_at,m.id`, actor)
	if err != nil {
		return nil, repository.Errors.Translate("member.ListActiveByIdentity", err)
	}
	defer rows.Close()
	var items []*domain.Member
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("member.ListActiveByIdentity", err)
		}
		items = append(items, toDomain(m))
	}
	return items, rows.Err()
}
