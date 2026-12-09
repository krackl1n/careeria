package resumepreference

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Preference, expected int64) error {
	const updateQuery = `
UPDATE public.candidate_resume_preferences
SET primary_resume_id = $2,
    VERSION = $3,
              updated_at = $5
WHERE candidate_id = $1
    AND created_at = $4
    AND VERSION = $6
`

	if entity == nil || expected < 1 {
		return apperr.Wrap("resumepreference.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("resumepreference.Update", errorsdomain.ErrConflict)
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, s.CandidateID,
		s.PrimaryResumeID,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		expected)
	if err != nil {
		return repository.Errors.Translate("update resumepreference", err)
	}

	if tag.RowsAffected() != 1 {
		return apperr.Wrap("resumepreference.Update", errorsdomain.ErrConflict)
	}

	return nil
}
