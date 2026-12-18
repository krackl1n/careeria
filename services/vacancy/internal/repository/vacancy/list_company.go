package vacancy

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

func (r *PostgresRepository) ListCompany(ctx context.Context, companyID uuid.UUID, public bool, limit int, cursor *readmodel.Cursor) (readmodel.Page, error) {
	const listCompanyQuery = `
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
WHERE v.company_id = $1
    AND ($2::timestamptz IS NULL
         OR (v.created_at,
             v.id) < ($2,
                      $3::UUID))
ORDER BY v.created_at DESC,
         v.id DESC
LIMIT $4
`

	const listPublishedQuery = `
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
WHERE ($1::uuid = '00000000-0000-0000-0000-000000000000' OR v.company_id = $1)
    AND v.status = 'PUBLISHED'
    AND ($2::timestamptz IS NULL
         OR (v.published_at,
             v.id) < ($2,
                      $3::UUID))
ORDER BY v.published_at DESC,
         v.id DESC
LIMIT $4
`

	if (!public && companyID == uuid.Nil) || limit < 1 || limit > 100 {
		return readmodel.Page{}, fmt.Errorf("list vacancies: %w", domain.ErrInvalidVacancy)
	}

	var beforeTime *time.Time
	var beforeID *uuid.UUID
	if cursor != nil {
		if cursor.Time.IsZero() || cursor.ID == uuid.Nil {
			return readmodel.Page{}, fmt.Errorf("list vacancies: %w: invalid cursor", domain.ErrInvalidVacancy)
		}

		beforeTime = &cursor.Time
		beforeID = &cursor.ID
	}

	query := listCompanyQuery
	if public {
		query = listPublishedQuery
	}

	rows, err := r.client.Executor(ctx).Query(ctx, query, companyID, beforeTime, beforeID, limit+1)
	if err != nil {
		return readmodel.Page{}, repository.Errors.Translate("list vacancies", err)
	}

	defer rows.Close()
	page := readmodel.Page{Vacancies: []*domain.Vacancy{}}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.Page{}, repository.Errors.Translate("list vacancies", err)
		}

		if len(page.Vacancies) == limit {
			last := page.Vacancies[limit-1]
			timestamp := last.CreatedAt
			if public {
				timestamp = last.PublishedAt
			}

			page.Next = &readmodel.Cursor{
				Time: timestamp,
				ID:   last.ID,
			}
			break
		}

		page.Vacancies = append(page.Vacancies, toDomain(m))
	}

	if err := rows.Err(); err != nil {
		return readmodel.Page{}, repository.Errors.Translate("list vacancies", err)
	}

	return page, nil
}
