package candidateview

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresReader) educations(ctx context.Context, id uuid.UUID) ([]education.Education, error) {
	const query = `
SELECT id,
       candidate_id,
       institution,
       program,
       degree,
       field_of_study,
       started_on,
       ended_on,
       VERSION,
       created_at,
       updated_at
FROM public.educations
WHERE candidate_id = $1
ORDER BY started_on DESC NULLS LAST,
         id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, id)
	if err != nil {
		return nil, repository.Errors.Translate("read candidate educations", err)
	}

	defer rows.Close()
	result := []education.Education{}
	for rows.Next() {
		var item education.Education
		var started pgtype.Date
		var ended pgtype.Date
		if err := rows.Scan(
			&item.ID,
			&item.CandidateID,
			&item.Studies.Institution,
			&item.Studies.Program,
			&item.Studies.Degree,
			&item.Studies.FieldOfStudy,
			&started,
			&ended,
			&item.Version,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, repository.Errors.Translate("scan candidate data", err)
		}

		item.Studies.StartedOn = postgres.DateValue(started)
		item.Studies.EndedOn = postgres.DateValue(ended)
		result = append(result, item)
	}

	return result, repository.Errors.Translate("read candidate educations", rows.Err())
}
