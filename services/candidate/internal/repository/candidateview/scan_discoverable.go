package candidateview

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresReader) ScanDiscoverable(ctx context.Context, limit int, cursor *view.Cursor) (view.Page, error) {
	if err := pgutil.Page(limit, cursor); err != nil {
		return view.Page{}, apperr.Wrap("candidateview.ScanDiscoverable", err)
	}

	var beforeTime *time.Time
	var beforeID *uuid.UUID
	if cursor != nil {
		beforeTime = &cursor.CreatedAt
		beforeID = &cursor.ID
	}

	result := view.Page{Candidates: []view.Card{}}
	const query = `
SELECT p.id,
       p.identity_id,
       p.created_at,
       p.display_name,
       p.headline,
       p.about,
       p.location,
       p.timezone,
       p.search_status,
       cp.desired_roles,
       cp.seniority_levels,
       cp.employment_types,
       cp.work_formats,
       cp.preferred_locations,
       cp.willing_to_relocate,
       (cp.compensation_min * 100)::bigint,
       (cp.compensation_max * 100)::bigint,
       cp.compensation_currency,
       cp.compensation_period
FROM public.candidate_profiles p
JOIN public.career_preferences cp ON cp.candidate_id = p.id
WHERE p.lifecycle = 'ACTIVE'
    AND p.visibility = 'RECRUITERS'
    AND ($1::timestamptz IS NULL
         OR (p.created_at,
             p.id) < ($1,
                      $2::UUID))
ORDER BY p.created_at DESC,
         p.id DESC
LIMIT $3
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, beforeTime, beforeID, limit+1)
	if err != nil {
		return view.Page{}, repository.Errors.Translate("scan candidates", err)
	}

	for rows.Next() {
		row, err := scanCard(rows)
		if err != nil {
			rows.Close()
			return view.Page{}, apperr.Wrap("candidateview.ScanDiscoverable", err)
		}

		if len(result.Candidates) == limit {
			last := result.Candidates[limit-1]
			result.Next = &view.Cursor{
				CreatedAt: last.CreatedAt,
				ID:        last.CandidateID,
			}
			break
		}

		result.Candidates = append(result.Candidates, toCard(row))
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return view.Page{}, repository.Errors.Translate("scan candidates", err)
	}

	if err := r.loadCardCollections(ctx, result.Candidates); err != nil {
		return view.Page{}, apperr.Wrap("candidateview.ScanDiscoverable", err)
	}
	return result, nil
}
