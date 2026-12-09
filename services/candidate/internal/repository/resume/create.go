package resume

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Resume, requestID uuid.UUID, requestHash string) error {
	const createQuery = `
INSERT INTO public.resumes(id, candidate_id, title, LANGUAGE, lifecycle, active_version_id, VERSION, created_at, updated_at, create_request_id, create_request_hash)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
`

	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return apperr.Wrap("resume.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("resume.Create", errorsdomain.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.ID,
		s.CandidateID,
		s.Title,
		s.Language,
		s.Lifecycle,
		s.ActiveVersionID,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		requestID,
		requestHash)
	return repository.Errors.Translate("create resume", err)
}
