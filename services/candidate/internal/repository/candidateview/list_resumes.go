package candidateview

import (
	"context"
	"time"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresReader) ListResumes(ctx context.Context, candidateID uuid.UUID, owner bool, limit int, cursor *view.Cursor) (view.ResumePage, error) {
	if err := pgutil.Page(limit, cursor); err != nil {
		return view.ResumePage{}, repository.Errors.Translate("scan candidate data", err)
	}

	var beforeTime *time.Time
	var beforeID *uuid.UUID
	if cursor != nil {
		beforeTime = &cursor.CreatedAt
		beforeID = &cursor.ID
	}

	const query = `
SELECT t.id,
       t.candidate_id,
       t.title,
       t.language,
       t.lifecycle,
       t.active_version_id,
       t.version,
       t.created_at,
       t.updated_at
FROM public.resumes t
JOIN public.candidate_profiles p ON p.id = t.candidate_id
WHERE t.candidate_id = $1
    AND ($2
         OR (p.lifecycle = 'ACTIVE'
             AND p.visibility = 'RECRUITERS'
             AND t.lifecycle = 'ACTIVE'
             AND EXISTS
                 (SELECT 1
                  FROM public.resume_versions v
                  WHERE v.id = t.active_version_id
                      AND v.status = 'READY')))
    AND ($3::timestamptz IS NULL OR(t.created_at, t.id) < ($3,
                                                           $4::UUID))
ORDER BY t.created_at DESC,
         t.id DESC
LIMIT $5
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, candidateID, owner, beforeTime, beforeID, limit+1)
	if err != nil {
		return view.ResumePage{}, repository.Errors.Translate("list resumes", err)
	}

	defer rows.Close()
	result := view.ResumePage{Resumes: []resume.Resume{}}
	for rows.Next() {
		var item resume.Resume
		if err := rows.Scan(
			&item.ID,
			&item.CandidateID,
			&item.Title,
			&item.Language,
			&item.Lifecycle,
			&item.ActiveVersionID,
			&item.Version,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return view.ResumePage{}, repository.Errors.Translate("scan candidate data", err)
		}

		if len(result.Resumes) == limit {
			last := result.Resumes[limit-1]
			result.Next = &view.Cursor{
				CreatedAt: last.CreatedAt,
				ID:        last.ID,
			}
			break
		}

		result.Resumes = append(result.Resumes, item)
	}

	return result, repository.Errors.Translate("list resumes", rows.Err())
}
