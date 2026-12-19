package application

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.JobApplication) error {
	if entity == nil || entity.Version != 1 || len(entity.History) != 1 || !entity.History[0].IsInitial() || entity.CurrentStage != domain.StageApplied {
		return fmt.Errorf("application.Create: %w", repository.ErrInvalid)
	}
	const query = `
WITH inserted AS (
 INSERT INTO public.applications (
  id, vacancy_id, candidate_id, current_stage, version, created_at, updated_at,
  resume_id, resume_version_id, resume_title, cover_letter, vacancy_title,company_name,company_id
 ) VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($13,'')::uuid,NULLIF($14,'')::uuid,$15,$16,$17,$18,NULLIF($19,'')::uuid)
 RETURNING id, version
)
INSERT INTO public.stage_transitions (
 id, application_id, ordinal, from_stage, to_stage, actor_id, reason, occurred_at
)
SELECT $8, id, version, NULL, $9, $10, $11, $12
FROM inserted
`
	transition := entity.History[0]
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.VacancyID,
		entity.CandidateID,
		string(entity.CurrentStage),
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		transition.ID,
		string(transition.ToStage),
		transition.ChangedBy,
		transition.Reason,
		transition.ChangedAt,
		entity.ResumeID, entity.ResumeVersionID, entity.ResumeTitle, entity.CoverLetter, entity.VacancyTitle, entity.CompanyName, entity.CompanyID,
	)
	if pg := postgres.AsPgError(err); pg != nil && pg.Code == "23505" && pg.ConstraintName == "ux_applications_active" {
		return fmt.Errorf("application.Create: %w", domain.ErrActiveApplicationExists)
	}
	return databaseErrors.Translate("application.Create", err)
}
