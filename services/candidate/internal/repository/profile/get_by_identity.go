package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (r *PostgresRepository) GetByIdentity(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	const getByIdentityQuery = `
SELECT t.id,
       t.identity_id,
       t.display_name,
       t.headline,
       t.about,
       t.location,
       t.timezone,
       t.lifecycle,
       t.search_status,
       t.visibility,
       t.contact_visibility,
       t.version,
       t.created_at,
       t.updated_at,
       ARRAY
    (SELECT label
     FROM public.candidate_profile_links
     WHERE candidate_id = t.id
     ORDER BY POSITION),
       ARRAY
    (SELECT url
     FROM public.candidate_profile_links
     WHERE candidate_id = t.id
     ORDER BY POSITION)
FROM public.candidate_profiles t
WHERE t.identity_id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getByIdentityQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("profile.GetByIdentity", err)
	}

	return toDomain(m)
}
