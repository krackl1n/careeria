package candidateview

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresReader) experiences(ctx context.Context, id uuid.UUID) ([]experience.Experience, error) {
	const query = `
SELECT id,
       candidate_id,
       company_name,
       company_id,
       title,
       description,
       started_on,
       ended_on,
       VERSION,
       created_at,
       updated_at
FROM public.work_experiences
WHERE candidate_id = $1
ORDER BY started_on DESC NULLS LAST,
         id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, id)
	if err != nil {
		return nil, repository.Errors.Translate("read candidate experiences", err)
	}

	defer rows.Close()
	result := []experience.Experience{}
	for rows.Next() {
		var item experience.Experience
		var started pgtype.Date
		var ended pgtype.Date
		var companyID pgtype.UUID
		if err := rows.Scan(
			&item.ID,
			&item.CandidateID,
			&item.Employment.CompanyName,
			&companyID,
			&item.Employment.Title,
			&item.Employment.Description,
			&started,
			&ended,
			&item.Version,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, repository.Errors.Translate("scan candidate data", err)
		}

		item.Employment.StartedOn = postgres.DateValue(started)
		item.Employment.EndedOn = postgres.DateValue(ended)
		item.Employment.CompanyID = postgres.UUIDValue(companyID)
		result = append(result, item)
	}

	return result, repository.Errors.Translate("read candidate experiences", rows.Err())
}
