package experience

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Experience, requestID uuid.UUID, requestHash string) error {
	const createQuery = `
INSERT INTO public.work_experiences(id, candidate_id, company_name, company_id, title, description, started_on, ended_on, VERSION, created_at, updated_at, create_request_id, create_request_hash)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
`

	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return apperr.Wrap("experience.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("experience.Create", errorsdomain.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.ID,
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
		requestID,
		requestHash)
	return repository.Errors.Translate("create experience", err)
}
