package review

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) List(ctx context.Context, sessionID uuid.UUID) ([]*domain.Review, error) {
	const query = `
SELECT
    r.id,
    r.session_id,
    r.reviewer_identity_id,
    r.feedback,
    r.version,
    r.created_at,
    r.updated_at,
    ARRAY(SELECT criterion_key FROM public.review_scores WHERE review_id=r.id ORDER BY criterion_key),
    ARRAY(SELECT score FROM public.review_scores WHERE review_id=r.id ORDER BY criterion_key)
FROM public.assessment_manual_reviews r
WHERE r.session_id=$1
ORDER BY r.reviewer_identity_id,r.id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, sessionID)
	if err != nil {
		return nil, repository.Errors.Translate("review.List", err)
	}

	defer rows.Close()
	result := make([]*domain.Review, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("review.List", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return nil, err
		}

		result = append(result, entity)
	}

	return result, repository.Errors.Translate("review.List", rows.Err())
}
