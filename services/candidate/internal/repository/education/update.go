package education

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Education, expected int64) error {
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

	if entity == nil || expected < 1 {
		return apperr.Wrap("education.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("education.Update", errorsdomain.ErrConflict)
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, s.ID,
		s.CandidateID,
		s.Studies.Institution,
		s.Studies.Program,
		s.Studies.Degree,
		s.Studies.FieldOfStudy,
		postgres.OptionalTime(s.Studies.StartedOn),
		postgres.OptionalTime(s.Studies.EndedOn),
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		expected)
	if err != nil {
		return repository.Errors.Translate("update education", err)
	}

	if tag.RowsAffected() != 1 {
		return apperr.Wrap("education.Update", errorsdomain.ErrConflict)
	}

	return nil
}
