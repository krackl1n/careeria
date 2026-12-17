package session

import (
	"context"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) saveEvidence(ctx context.Context, entity *domain.Session) error {
	const submissionsQuery = `
INSERT INTO public.evaluation_submissions(session_id,submission_id,position)
SELECT $1,id,(ordinality-1)::integer
FROM unnest($2::uuid[]) WITH ORDINALITY AS evidence(id,ordinality)
`

	const reviewsQuery = `
INSERT INTO public.evaluation_reviews(session_id,review_id,position)
SELECT $1,id,(ordinality-1)::integer
FROM unnest($2::uuid[]) WITH ORDINALITY AS evidence(id,ordinality)
`
	_, err := r.client.Executor(ctx).Exec(ctx, submissionsQuery, entity.ID, entity.Result.SubmissionIDs())
	if err != nil {
		return repository.Errors.Translate("session.saveSubmissionEvidence", err)
	}

	_, err = r.client.Executor(ctx).Exec(ctx, reviewsQuery, entity.ID, entity.Result.ReviewIDs())

	return repository.Errors.Translate("session.saveReviewEvidence", err)
}
