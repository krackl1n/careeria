package education

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Education, requestID uuid.UUID, requestHash string) error {
	const createQuery = `
INSERT INTO public.educations(id, candidate_id, institution, program, degree, field_of_study, started_on, ended_on, VERSION, created_at, updated_at, create_request_id, create_request_hash)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
`

	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return apperr.Wrap("education.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("education.Create", errorsdomain.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.ID,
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
		requestID,
		requestHash)
	return repository.Errors.Translate("create education", err)
}
