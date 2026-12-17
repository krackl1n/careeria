package assessmentview

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) ListAssigned(ctx context.Context, candidateID uuid.UUID, statuses []session.Status, limit int, cursor *readmodel.TimeCursor) (readmodel.AssignedPage, error) {
	if err := repository.ValidatePage(limit, cursor); err != nil {
		return readmodel.AssignedPage{}, err
	}

	filters := make([]string, len(statuses))
	for i, status := range statuses {
		if !status.Valid() {
			return readmodel.AssignedPage{}, fmt.Errorf("assessmentview.ListAssigned: %w", repository.ErrInvalid)
		}

		filters[i] = string(status)
	}

	var at, id any
	if cursor != nil {
		at, id = cursor.CreatedAt, cursor.ID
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
    ARRAY(SELECT review_id FROM public.evaluation_reviews WHERE session_id=s.id ORDER BY position),
    t.id,
    t.title,
    r.assessment_type,
    r.time_limit_minutes,
    r.passing_threshold
FROM public.assessment_sessions s
JOIN public.template_revisions r ON r.id=s.revision_id
JOIN public.assessment_templates t ON t.id=r.template_id
WHERE s.candidate_id=$1
  AND (cardinality($2::text[])=0 OR s.status=ANY($2::text[]))
  AND ($3::timestamptz IS NULL OR (s.created_at,s.id)<($3,$4::uuid))
ORDER BY s.created_at DESC,s.id DESC
LIMIT $5
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, candidateID, filters, at, id, limit+1)
	if err != nil {
		return readmodel.AssignedPage{}, repository.Errors.Translate("assessmentview.ListAssigned", err)
	}

	defer rows.Close()
	result := readmodel.AssignedPage{}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.AssignedPage{}, repository.Errors.Translate("assessmentview.ListAssigned", err)
		}

		item, err := toDomain(m)
		if err != nil {
			return readmodel.AssignedPage{}, err
		}

		result.Assessments = append(result.Assessments, item)
	}
	if err := rows.Err(); err != nil {
		return readmodel.AssignedPage{}, repository.Errors.Translate("assessmentview.ListAssigned", err)
	}

	if len(result.Assessments) > limit {
		last := result.Assessments[limit-1].Session
		result.Next = &readmodel.TimeCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		result.Assessments = result.Assessments[:limit]
	}

	return result, nil
}
