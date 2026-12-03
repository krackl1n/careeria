package preferences

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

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

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Preferences, expected int64) error {
	if entity == nil || expected < 1 {
		return errorsdomain.ErrInvalid
	}

	s := (*entity)
	if s.Version-1 != expected {
		return errorsdomain.ErrConflict
	}

	args, err := values(s)
	if err != nil {
		return err
	}

	args = append(args, expected)
	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, args...)
	if err != nil {
		return pgutil.Error("update preferences", err)
	}

	if tag.RowsAffected() != 1 {
		return errorsdomain.ErrConflict
	}

	return nil
}
