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

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Preferences, expected int64) error {
	const updateQuery = `
UPDATE public.career_preferences
SET desired_roles = $2,
    seniority_levels = $3,
    employment_types = $4,
    work_formats = $5,
    preferred_locations = $6,
    willing_to_relocate = $7,
    compensation_min = $8::bigint::numeric / 100,
    compensation_max = $9::bigint::numeric / 100,
    compensation_currency = $10,
    compensation_period = $11,
    VERSION = $12,
              updated_at = $14
WHERE candidate_id = $1
    AND created_at = $13
    AND VERSION = $15
`

	if entity == nil || expected < 1 {
		return apperr.Wrap("preferences.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("preferences.Update", errorsdomain.ErrConflict)
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, s.CandidateID,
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
		s.UpdatedAt,
		expected)
	if err != nil {
		return repository.Errors.Translate("update preferences", err)
	}

	if tag.RowsAffected() != 1 {
		return apperr.Wrap("preferences.Update", errorsdomain.ErrConflict)
	}

	return nil
}
