package resumepreference

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Preference, expected int64) error {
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
	tag, err := r.client.Executor(ctx).Exec(ctx, `UPDATE public.candidate_resume_preferences SET primary_resume_id=$2,version=$3,updated_at=$5 WHERE candidate_id=$1 AND created_at=$4 AND version=$6`, args...)
	if err != nil {
		return pgutil.Error("update resumepreference", err)
	}
	if tag.RowsAffected() != 1 {
		return errorsdomain.ErrConflict
	}
	return nil
}
