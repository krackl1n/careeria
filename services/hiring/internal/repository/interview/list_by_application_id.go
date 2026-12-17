package interview

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

func (r *PostgresRepository) ListByApplicationID(ctx context.Context, id uuid.UUID) ([]*domain.Interview, error) {
	const query = `
SELECT i.id, i.application_id, i.interview_type, i.meeting_format, i.status,
 i.scheduled_start_at, i.scheduled_end_at, i.meeting_room_url,
 i.version, i.created_at, i.updated_at,
 p.identity_id, p.role, f.score, f.notes, f.submitted_at
FROM public.interviews i
LEFT JOIN public.interview_participants p ON p.interview_id=i.id
LEFT JOIN public.interview_feedback f ON f.interview_id=p.interview_id AND f.author_id=p.identity_id
WHERE i.application_id=$1
ORDER BY i.created_at,i.id,p.identity_id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, id)
	if err != nil {
		return nil, databaseErrors.Translate("interview.ListByApplicationID", err)
	}
	defer rows.Close()
	models, err := scanRows(rows)
	if err != nil {
		return nil, databaseErrors.Translate("interview.ListByApplicationID", err)
	}
	entities := toDomain(models)
	return entities, nil
}
