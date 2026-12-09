package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Resume, expected int64) error {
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

	if entity == nil || expected < 1 {
		return apperr.Wrap("resume.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("resume.Update", errorsdomain.ErrConflict)
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, s.ID,
		s.CandidateID,
		s.Title,
		s.Language,
		s.Lifecycle,
		s.ActiveVersionID,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		expected)
	if err != nil {
		return repository.Errors.Translate("update resume", err)
	}

	if tag.RowsAffected() != 1 {
		return apperr.Wrap("resume.Update", errorsdomain.ErrConflict)
	}

	return nil
}
