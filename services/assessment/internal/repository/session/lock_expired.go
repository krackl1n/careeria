package session

import (
	"context"
	"fmt"
	"time"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) LockExpired(ctx context.Context, now time.Time, limit int) ([]*domain.Session, error) {
	if err := repository.RequireTransaction(ctx, "session.LockExpired"); err != nil {
		return nil, err
	}

	if now.IsZero() || limit < 1 || limit > 1000 {
		return nil, fmt.Errorf("session.LockExpired: %w", repository.ErrInvalid)
	}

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
WHERE (s.status='SCHEDULED' AND s.valid_until<=$1) OR (s.status='IN_PROGRESS' AND s.expires_at<=$1)
ORDER BY LEAST(s.valid_until,s.expires_at),s.id
LIMIT $2
FOR UPDATE OF s SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("session.LockExpired", err)
	}

	defer rows.Close()
	result := make([]*domain.Session, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("session.LockExpired", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return nil, repository.Errors.Translate("session.LockExpired", err)
		}

		result = append(result, entity)
	}

	return result, repository.Errors.Translate("session.LockExpired", rows.Err())
}
