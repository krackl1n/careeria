package application

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

func (r *PostgresRepository) GetActiveByCandidateAndVacancy(ctx context.Context, candidateID, vacancyID uuid.UUID) (*domain.JobApplication, error) {
	const query = selectApplication + `
WHERE candidate_id = $1 AND vacancy_id = $2
 AND current_stage NOT IN ('HIRED','REJECTED','WITHDRAWN')
`
	source := r.client.Executor(ctx).QueryRow(
		ctx,
		query,
		candidateID,
		vacancyID,
	)
	model, err := scan(source)
	if err != nil {
		return nil, databaseErrors.Translate("application.GetActiveByCandidateAndVacancy", err)
	}
	return toDomain(model), nil
}
