package invitation

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	errorsdomain "github.com/krackl1n/careeria/services/company/internal/domain"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Invitation) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("save batch: %w", repository.ErrTransactionRequired)
	}

	if len(entities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(entities))
	companyIDs := make([]uuid.UUID, len(entities))
	versions := make([]int64, len(entities))
	statuses := make([]string, len(entities))
	acceptedAt := make([]pgtype.Timestamptz, len(entities))
	updatedAt := make([]time.Time, len(entities))
	for i, entity := range entities {
		if entity == nil || entity.Version < 2 {
			return fmt.Errorf("update invitation batch: %w", repository.ErrInvalid)
		}
		ids[i] = entity.ID
		companyIDs[i] = entity.CompanyID
		versions[i] = entity.Version
		statuses[i] = string(entity.Status)
		updatedAt[i] = entity.UpdatedAt
		acceptedAt[i] = pgtype.Timestamptz{Time: entity.AcceptedAt, Valid: !entity.AcceptedAt.IsZero()}
	}

	const query = `
WITH updated AS (
 UPDATE public.company_invitations i
 SET status = input.status, accepted_at = input.accepted_at,
     version = input.version, updated_at = input.updated_at
 FROM UNNEST($1::uuid[],$2::uuid[],$3::bigint[],$4::text[],$5::timestamptz[],$6::timestamptz[])
 AS input(id,company_id,version,status,accepted_at,updated_at)
 WHERE i.id = input.id AND i.company_id = input.company_id AND i.version = input.version - 1
 RETURNING i.id
)
SELECT count(*) FROM updated
`
	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, ids, companyIDs, versions, statuses, acceptedAt, updatedAt).Scan(&count)
	if err != nil {
		return repository.Errors.Translate("update invitation batch", err)
	}

	if count != len(entities) {
		return fmt.Errorf("update invitation batch: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
