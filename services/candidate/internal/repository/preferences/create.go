package preferences

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Preferences) error {
	const createQuery = `
INSERT INTO public.career_preferences(candidate_id, desired_roles, seniority_levels, employment_types, work_formats, preferred_locations, willing_to_relocate, compensation_min, compensation_max, compensation_currency, compensation_period, VERSION, created_at, updated_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8::bigint::numeric / 100,$9::bigint::numeric / 100,$10,$11,$12,$13,$14)
`

	if entity == nil {
		return apperr.Wrap("preferences.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("preferences.Create", errorsdomain.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.CandidateID,
		postgres.Strings(s.CareerPlan.DesiredRoles),
		postgres.Strings(s.CareerPlan.SeniorityLevels),
		postgres.Strings(s.CareerPlan.EmploymentTypes),
		postgres.Strings(s.CareerPlan.WorkFormats),
		postgres.Strings(s.CareerPlan.PreferredLocations),
		pgutil.RelocationValue(s.CareerPlan.Relocation),
		pgutil.Amount(s.CareerPlan.Compensation.Minimum),
		pgutil.Amount(s.CareerPlan.Compensation.Maximum),
		s.CareerPlan.Compensation.Currency,
		s.CareerPlan.Compensation.Period,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt)
	return repository.Errors.Translate("create preferences", err)
}
