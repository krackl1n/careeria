package review

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Review, requestID uuid.UUID, requestHash string) error {
	if err := repository.RequireTransaction(ctx, "review.Create"); err != nil {
		return err
	}

	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("review.Create: %w", repository.ErrInvalid)
	}

	if err := repository.ValidateCreation(requestID, requestHash); err != nil {
		return err
	}

	const guardQuery = `
SELECT id FROM public.assessment_sessions
WHERE id=$1 AND status='SUBMITTED'
FOR UPDATE
`

	var sessionID uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, guardQuery, entity.SessionID).Scan(&sessionID); err != nil {
		if postgres.ClassifyError(err) == postgres.ErrorNotFound {
			return fmt.Errorf("review.Create session guard: %w", errorsdomain.ErrVersionConflict)
		}

		return repository.Errors.Translate("review.Create session guard", err)
	}

	const query = `
INSERT INTO public.assessment_manual_reviews (
    id,
    session_id,
    reviewer_identity_id,
    feedback,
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
    $9
)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query,
		entity.ID,
		entity.SessionID,
		entity.ReviewerIdentityID,
		entity.Feedback,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		requestID,
		requestHash,
	)
	if err != nil {
		return repository.Errors.Translate("review.Create", err)
	}

	keys := make([]string, len(entity.Scores))
	scores := make([]int32, len(entity.Scores))
	for i, item := range entity.Scores {
		keys[i] = item.CriterionKey
		scores[i] = int32(item.Score)
	}

	const scoresQuery = `
INSERT INTO public.review_scores(review_id,criterion_key,score)
SELECT $1,key,score FROM unnest($2::text[],$3::integer[]) AS ratings(key,score)
`
	_, err = r.client.Executor(ctx).Exec(ctx, scoresQuery, entity.ID, keys, scores)
	if err != nil {
		return repository.Errors.Translate("review.Create scores", err)
	}

	return nil
}
