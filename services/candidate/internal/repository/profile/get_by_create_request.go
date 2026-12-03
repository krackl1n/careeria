package profile

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

const getByCreateRequestQuery = `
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
     ORDER BY POSITION),
       t.create_request_hash
FROM public.candidate_profiles t
WHERE t.create_request_id = $1
`

func (r *PostgresRepository) GetByCreateRequest(ctx context.Context, id uuid.UUID) (*domain.Profile, string, error) {
	var hash string
	var entity *domain.Profile
	source := r.client.Executor(ctx).QueryRow(ctx, getByCreateRequestQuery, id)
	m, err := scanWithHash(source, &hash)
	if err != nil {
		return nil, "", err
	}

	entity, err = toDomain(m)
	return entity, hash, err
}
