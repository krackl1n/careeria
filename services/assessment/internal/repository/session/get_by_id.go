package session

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Session, error) {
	const query = `
SELECT
    s.id,
    s.revision_id,
    s.candidate_id,
    s.application_id,
    s.status,
    s.valid_until,
    s.started_at,
    s.expires_at,
    s.submitted_at,
    s.final_score,
    s.is_passed,
    s.algorithm_version,
    s.evaluation_session_version,
    s.evaluated_at,
    s.version,
    s.created_at,
    s.updated_at,
    ARRAY(SELECT reviewer_identity_id FROM public.session_reviewers WHERE session_id=s.id ORDER BY position),
    ARRAY(SELECT submission_id FROM public.evaluation_submissions WHERE session_id=s.id ORDER BY position),
    ARRAY(SELECT review_id FROM public.evaluation_reviews WHERE session_id=s.id ORDER BY position)
FROM public.assessment_sessions s
WHERE s.id=$1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("session.GetByID", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("session.GetByID", err)
	}

	return entity, nil
}
