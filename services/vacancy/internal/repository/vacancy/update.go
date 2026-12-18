package vacancy

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Vacancy, expectedVersion int64) error {
	if entity == nil || expectedVersion < 1 {
		return fmt.Errorf("update vacancy: %w", domain.ErrInvalidVacancy)
	}

	s := (*entity)
	if s.Version-1 != expectedVersion {
		return apperr.Wrap("vacancy.Update", domain.ErrVersionConflict)
	}

	keys := make([]string, len(s.JobDescription.Skills))
	names := make([]string, len(s.JobDescription.Skills))
	for i, skill := range s.JobDescription.Skills {
		keys[i] = skill.Key
		names[i] = skill.DisplayName
	}

	var minimum *int64
	var maximum *int64
	var currency pgtype.Text
	var period pgtype.Text
	var tax pgtype.Text
	var bonus *string
	if c := s.JobDescription.Compensation; c != nil {
		if c.Minimum != nil {
			v := int64(*c.Minimum)
			minimum = &v
		}

		if c.Maximum != nil {
			v := int64(*c.Maximum)
			maximum = &v
		}

		currency = pgtype.Text{
			String: c.Currency,
			Valid:  c.Currency != "",
		}
		period = pgtype.Text{
			String: c.Period,
			Valid:  c.Period != "",
		}
		tax = pgtype.Text{
			String: string(c.TaxBasis),
			Valid:  c.TaxBasis != "",
		}
		bonus = c.Bonus
	}

	var updated bool
	err := r.client.Executor(ctx).QueryRow(ctx, `
WITH updated AS
    (UPDATE public.vacancies
     SET title = $4,
         description = $5,
         work_format = $6,
         LOCATION = $7,
                    required_experience = $8,
                    employment_type = $9,
                    status = $10,
                    VERSION = $11,
                              updated_at = $13,
                              first_published_at = $14,
                              published_at = $15,
                              closed_at = $16,
                              compensation_min = $17::numeric / 100,
                              compensation_max = $18::numeric / 100,
                              compensation_currency = $19,
                              compensation_period = $20,
                              compensation_tax_basis = $21,
                              compensation_bonus = $22, seniority=$26,specialization=$27
     WHERE id = $1
         AND company_id = $2
         AND author_id = $3
         AND created_at = $12
         AND VERSION = $25 RETURNING id),
     skills AS
    (SELECT *
     FROM UNNEST($23::text[],$24::text[]) AS skill(KEY, name)),
     removed AS
    (DELETE
     FROM public.vacancy_skills s USING updated u
     WHERE s.vacancy_id = u.id
         AND NOT EXISTS
             (SELECT 1
              FROM skills
              WHERE KEY = s.skill_key)),
     saved AS
    (INSERT INTO public.vacancy_skills(vacancy_id, skill_key, display_name) SELECT u.id,
                                                                                   skills.key,
                                                                                   skills.name
     FROM updated u
     CROSS JOIN skills ON CONFLICT(vacancy_id, skill_key) DO UPDATE
     SET display_name = EXCLUDED.display_name)
SELECT EXISTS
    (SELECT 1
     FROM updated)
`, s.ID,
		s.CompanyID,
		s.AuthorID,
		s.JobDescription.Title,
		s.JobDescription.Description,
		string(s.JobDescription.WorkFormat),
		s.JobDescription.Location,
		s.JobDescription.RequiredExperience,
		s.JobDescription.EmploymentType,
		string(s.Status),
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		pgtype.Timestamptz{
			Time:  s.FirstPublishedAt,
			Valid: !s.FirstPublishedAt.IsZero(),
		},
		pgtype.Timestamptz{
			Time:  s.PublishedAt,
			Valid: !s.PublishedAt.IsZero(),
		},
		pgtype.Timestamptz{
			Time:  s.ClosedAt,
			Valid: !s.ClosedAt.IsZero(),
		},
		minimum,
		maximum,
		currency,
		period,
		tax,
		bonus,
		keys,
		names,
		expectedVersion, s.JobDescription.Seniority, s.JobDescription.Specialization).Scan(&updated)
	if err != nil {
		return repository.Errors.Translate("update vacancy", err)
	}

	if !updated {
		return apperr.Wrap("vacancy.Update", domain.ErrVersionConflict)
	}

	return nil
}
