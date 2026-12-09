package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Profile, requestID uuid.UUID, requestHash string) error {
	const createQuery = `
WITH inserted AS
    (INSERT INTO public.candidate_profiles(id, identity_id, display_name, headline, about, LOCATION, timezone, lifecycle, search_status, visibility, contact_visibility, VERSION, created_at, updated_at, create_request_id, create_request_hash)
     VALUES($1,
            $2,
            $3,
            $4,
            $5,
            $6,
            $7,
            $8,
            $9,
            $10,
            $11,
            $12,
            $13,
            $14,
            $17,
            $18) RETURNING id)
INSERT INTO public.candidate_profile_links(id, candidate_id, label, url, POSITION)
SELECT gen_random_uuid(),
       inserted.id,
       item.label,
       item.url,
       item.ordinality-1
FROM inserted
CROSS JOIN UNNEST($15::text[],$16::text[]) WITH
ORDINALITY AS item(label, url,
                   ORDINALITY)
`

	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return apperr.Wrap("profile.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("profile.Create", errorsdomain.ErrInvalid)
	}

	labels := make([]string, len(s.Presentation.Links))
	urls := make([]string, len(s.Presentation.Links))
	for i, link := range s.Presentation.Links {
		labels[i] = link.Label
		urls[i] = link.URL
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.ID,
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
		requestID,
		requestHash)
	return repository.Errors.Translate("create profile", err)
}
