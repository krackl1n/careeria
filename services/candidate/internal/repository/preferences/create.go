package preferences

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const createQuery = `
INSERT INTO public.career_preferences(candidate_id, desired_roles, seniority_levels, employment_types, work_formats, preferred_locations, willing_to_relocate, compensation_min, compensation_max, compensation_currency, compensation_period, VERSION, created_at, updated_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8::bigint::numeric / 100,$9::bigint::numeric / 100,$10,$11,$12,$13,$14)
`

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Preferences) error {
	if entity == nil {
		return errorsdomain.ErrInvalid
	}

	s := (*entity)
	if s.Version != 1 {
		return errorsdomain.ErrInvalid
	}

	args, err := values(s)
	if err != nil {
		return err
	}

	_, err = r.client.Executor(ctx).Exec(ctx, createQuery, args...)
	return pgutil.Error("create preferences", err)
}
