package vacancy

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

func (r *PostgresRepository) GetPublished(ctx context.Context, id uuid.UUID) (*domain.Vacancy, error) {
	const getpublishedQuery = `
SELECT v.id,
       v.company_id,
       v.company_name,v.seniority,v.specialization,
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
     ORDER BY s.skill_key)
FROM public.vacancies v
WHERE v.id = $1
    AND v.status = 'PUBLISHED'
`

	source := r.client.Executor(ctx).QueryRow(ctx, getpublishedQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("read vacancy", err)
	}

	return toDomain(m), nil
}
