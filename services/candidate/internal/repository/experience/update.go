package experience

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Experience, expected int64) error {
	const updateQuery = `
UPDATE public.work_experiences
SET company_name = $3,
    company_id = $4,
    title = $5,
    description = $6,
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
		return apperr.Wrap("experience.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("experience.Update", errorsdomain.ErrConflict)
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, s.ID,
		s.CandidateID,
		s.Employment.CompanyName,
		postgres.OptionalUUID(s.Employment.CompanyID),
		s.Employment.Title,
		s.Employment.Description,
		postgres.OptionalTime(s.Employment.StartedOn),
		postgres.OptionalTime(s.Employment.EndedOn),
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		expected)
	if err != nil {
		return repository.Errors.Translate("update experience", err)
	}

	if tag.RowsAffected() != 1 {
		return apperr.Wrap("experience.Update", errorsdomain.ErrConflict)
	}

	return nil
}
