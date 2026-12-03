package vacancy

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

const getByCreateRequestQuery = `
SELECT v.id,
       v.company_id,
       v.author_id,
       v.title,
       v.description,
       v.work_format,
       v.location,
       v.required_experience,
       v.employment_type,
       v.status,
       v.version,
       v.created_at,
       v.updated_at,
       v.first_published_at,
       v.published_at,
       v.closed_at,
       (v.compensation_min * 100)::bigint,
       (v.compensation_max * 100)::bigint,
       v.compensation_currency,
       v.compensation_period,
       v.compensation_tax_basis,
       v.compensation_bonus,
       ARRAY
    (SELECT s.skill_key
     FROM public.vacancy_skills s
     WHERE s.vacancy_id = v.id
     ORDER BY s.skill_key),
       ARRAY
    (SELECT s.display_name
     FROM public.vacancy_skills s
     WHERE s.vacancy_id = v.id
     ORDER BY s.skill_key),
       v.create_request_hash
FROM public.vacancies v
WHERE v.create_request_id = $1
`

func (r *PostgresRepository) GetByCreateRequest(ctx context.Context, id uuid.UUID) (*domain.Vacancy, string, error) {
	var hash string
	source := r.client.Executor(ctx).QueryRow(ctx, getByCreateRequestQuery, id)
	m, err := scan(source, &hash)
	if err != nil {
		return nil, "", fmt.Errorf("get create request: %w", err)
	}

	return toDomain(m), hash, nil
}
