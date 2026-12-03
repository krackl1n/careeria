package education

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const updateQuery = `
UPDATE public.educations
SET institution = $3,
    program = $4,
    degree = $5,
    field_of_study = $6,
    started_on = $7,
    ended_on = $8,
    VERSION = $9,
              updated_at = $11
WHERE id = $1
    AND candidate_id = $2
    AND created_at = $10
    AND VERSION = $12
`

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Education, expected int64) error {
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
		return pgutil.Error("update education", err)
	}

	if tag.RowsAffected() != 1 {
		return errorsdomain.ErrConflict
	}

	return nil
}
