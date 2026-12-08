package profile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Profile, expected int64) error {
	const updateQuery = `
WITH updated AS
    (UPDATE public.candidate_profiles
     SET display_name = $3,
         headline = $4,
         about = $5,
         LOCATION = $6,
                    timezone = $7,
                    lifecycle = $8,
                    search_status = $9,
                    visibility = $10,
                    contact_visibility = $11,
                    VERSION = $12,
                              updated_at = $14
     WHERE id = $1
         AND identity_id = $2
         AND created_at = $13
         AND VERSION = $17 RETURNING id),
     items AS
    (SELECT label,
            url,
     ORDINALITY-1 AS POSITION
     FROM UNNEST($15::text[],$16::text[]) WITH
     ORDINALITY AS item(label, url,
                        ORDINALITY)),
     removed AS
    (DELETE
     FROM public.candidate_profile_links l USING updated u
     WHERE l.candidate_id = u.id
         AND NOT EXISTS
             (SELECT 1
              FROM items
              WHERE POSITION = l.position)),
     saved AS
    (INSERT INTO public.candidate_profile_links(id, candidate_id, label, url, POSITION) SELECT gen_random_uuid(),
                                                                                               u.id,
                                                                                               i.label,
                                                                                               i.url,
                                                                                               i.position
     FROM updated u
     CROSS JOIN items i ON CONFLICT(candidate_id, POSITION) DO UPDATE
     SET label = EXCLUDED.label,
         url = EXCLUDED.url)
SELECT EXISTS
    (SELECT 1
     FROM updated)
`

	if entity == nil || expected < 1 {
		return apperr.Wrap("profile.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("profile.Update", errorsdomain.ErrConflict)
	}

	labels := make([]string, len(s.Presentation.Links))
	urls := make([]string, len(s.Presentation.Links))
	for i, link := range s.Presentation.Links {
		labels[i] = link.Label
		urls[i] = link.URL
	}

	var updated bool
	err := r.client.Executor(ctx).QueryRow(ctx, updateQuery, s.ID,
		s.IdentityID,
		s.Presentation.DisplayName,
		s.Presentation.Headline,
		s.Presentation.About,
		s.Presentation.Location,
		s.Presentation.Timezone,
		s.Lifecycle,
		s.SearchStatus,
		s.Visibility,
		s.ContactVisibility,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		labels,
		urls,
		expected).Scan(&updated)
	if err != nil {
		return repository.Errors.Translate("update profile", err)
	}

	if !updated {
		return apperr.Wrap("profile.Update", errorsdomain.ErrConflict)
	}

	return nil
}
