package resume

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const updateQuery = `
UPDATE public.resumes
SET title = $3,
    LANGUAGE = $4,
               lifecycle = $5,
               active_version_id = $6,
               VERSION = $7,
                         updated_at = $9
WHERE id = $1
    AND candidate_id = $2
    AND created_at = $8
    AND VERSION = $10
    AND lifecycle = 'ACTIVE'
`

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Resume, expected int64) error {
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
		return pgutil.Error("update resume", err)
	}

	if tag.RowsAffected() != 1 {
		return errorsdomain.ErrConflict
	}

	return nil
}
