package profile

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Profile, expected int64) error {
	if entity == nil || expected < 1 {
		return errorsdomain.ErrInvalid
	}
	s := entity.Snapshot()
	if s.Version-1 != expected {
		return errorsdomain.ErrConflict
	}
	args, err := values(s)
	if err != nil {
		return err
	}
	args = append(args, expected)
	var updated bool
	err = r.client.Executor(ctx).QueryRow(ctx, `WITH updated AS (UPDATE public.candidate_profiles SET display_name=$3,headline=$4,about=$5,location=$6,timezone=$7,lifecycle=$8,search_status=$9,visibility=$10,contact_visibility=$11,version=$12,updated_at=$14 WHERE id=$1 AND identity_id=$2 AND created_at=$13 AND version=$16 RETURNING id),items AS (SELECT item->>'Label' AS label,item->>'URL' AS url,ordinality-1 AS position FROM jsonb_array_elements($15::jsonb) WITH ORDINALITY AS x(item,ordinality)),removed AS (DELETE FROM public.candidate_profile_links l USING updated u WHERE l.candidate_id=u.id AND NOT EXISTS(SELECT 1 FROM items WHERE position=l.position)),saved AS (INSERT INTO public.candidate_profile_links(id,candidate_id,label,url,position) SELECT gen_random_uuid(),u.id,i.label,i.url,i.position FROM updated u CROSS JOIN items i ON CONFLICT(candidate_id,position) DO UPDATE SET label=EXCLUDED.label,url=EXCLUDED.url) SELECT EXISTS(SELECT 1 FROM updated)`, args...).Scan(&updated)
	if err != nil {
		return pgutil.Error("update profile", err)
	}
	if !updated {
		return errorsdomain.ErrConflict
	}
	return nil
}
