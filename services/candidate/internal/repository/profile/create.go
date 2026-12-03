package profile

import (
	"context"

	"github.com/google/uuid"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Profile, requestID uuid.UUID, requestHash string) error {
	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return errorsdomain.ErrInvalid
	}
	s := entity.Snapshot()
	if s.Version != 1 {
		return errorsdomain.ErrInvalid
	}
	args, err := values(s)
	if err != nil {
		return err
	}
	args = append(args, requestID, requestHash)
	_, err = r.client.Executor(ctx).Exec(ctx, `WITH inserted AS (INSERT INTO public.candidate_profiles(id,identity_id,display_name,headline,about,location,timezone,lifecycle,search_status,visibility,contact_visibility,version,created_at,updated_at,create_request_id,create_request_hash) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$16,$17) RETURNING id) INSERT INTO public.candidate_profile_links(id,candidate_id,label,url,position) SELECT gen_random_uuid(),inserted.id,item->>'Label',item->>'URL',ordinality-1 FROM inserted CROSS JOIN jsonb_array_elements($15::jsonb) WITH ORDINALITY AS x(item,ordinality)`, args...)
	return pgutil.Error("create profile", err)
}
