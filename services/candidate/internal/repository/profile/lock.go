package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	const lockQuery = `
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
WHERE t.id = $1
    FOR
    UPDATE OF t
`

	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, apperr.Wrap("profile.Lock", errorsdomain.ErrTransactionRequired)
	}

	source := r.client.Executor(ctx).QueryRow(ctx, lockQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("profile.Lock", err)
	}

	return toDomain(m)
}
