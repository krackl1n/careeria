package resumepreference

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Preference) error {
	const createQuery = `
INSERT INTO public.candidate_resume_preferences(candidate_id, primary_resume_id, VERSION, created_at, updated_at)
VALUES($1,$2,$3,$4,$5)
`

	if entity == nil {
		return apperr.Wrap("resumepreference.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("resumepreference.Create", errorsdomain.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.CandidateID,
		s.PrimaryResumeID,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt)
	return repository.Errors.Translate("create resumepreference", err)
}
