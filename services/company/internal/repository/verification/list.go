package verification

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) List(ctx context.Context, companyID uuid.UUID, statuses []domain.Status, limit int, beforeOrdinal int64) (readmodel.VerificationPage, error) {
	if companyID == uuid.Nil || len(statuses) == 0 || limit < 1 || limit == math.MaxInt || beforeOrdinal < 0 {
		return readmodel.VerificationPage{}, fmt.Errorf("verification.List: %w", repository.ErrInvalid)
	}
	for _, status := range statuses {
		if !status.Valid() {
			return readmodel.VerificationPage{}, fmt.Errorf("verification.List: %w: unknown status", repository.ErrInvalid)
		}
	}

	const query = `
SELECT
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
 version
FROM public.verification_requests
WHERE company_id = $1
  AND status = ANY($2::text[])
  AND ($3::bigint = 0 OR ordinal < $3)
ORDER BY ordinal DESC
LIMIT $4
`

	rows, err := r.client.Executor(ctx).Query(ctx, query, companyID, postgres.Strings(statuses), beforeOrdinal, limit+1)
	if err != nil {
		return readmodel.VerificationPage{}, repository.Errors.Translate("verification.List", err)
	}
	defer rows.Close()
	page := readmodel.VerificationPage{Requests: make([]*domain.Request, 0)}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.VerificationPage{}, repository.Errors.Translate("verification.List", err)
		}
		page.Requests = append(page.Requests, toDomain(m))
	}

	if err := rows.Err(); err != nil {
		return readmodel.VerificationPage{}, repository.Errors.Translate("verification.List", err)
	}

	if len(page.Requests) > limit {
		page.Requests = page.Requests[:limit]
		page.NextOrdinal = page.Requests[limit-1].Ordinal
	}

	return page, nil
}
