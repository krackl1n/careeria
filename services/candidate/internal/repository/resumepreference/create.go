package resumepreference

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const createQuery = `
INSERT INTO public.candidate_resume_preferences(candidate_id, primary_resume_id, VERSION, created_at, updated_at)
VALUES($1,$2,$3,$4,$5)
`

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Preference) error {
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
	return pgutil.Error("create resumepreference", err)
}
