package review

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByReviewer(ctx context.Context, sessionID, reviewerID uuid.UUID) (*domain.Review, error) {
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
WHERE r.session_id=$1 AND r.reviewer_identity_id=$2
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, sessionID, reviewerID))
	if err != nil {
		return nil, repository.Errors.Translate("review.GetByReviewer", err)
	}

	return toDomain(m)
}
