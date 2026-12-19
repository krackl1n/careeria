package vacancy

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Vacancy, requestID uuid.UUID, requestHash string) error {
	if entity == nil || requestID == uuid.Nil || requestHash == "" {
		return fmt.Errorf("create vacancy: %w", domain.ErrInvalidVacancy)
	}

	s := (*entity)
	if s.Status != domain.StatusDraft || s.Version != 1 {
		return fmt.Errorf("create vacancy: %w: draft version 1 required", domain.ErrInvalidVacancy)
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

	_, err := r.client.Executor(ctx).Exec(ctx, `
WITH inserted AS
    (INSERT INTO public.vacancies(id, company_id, author_id, title, description, work_format, LOCATION, required_experience, employment_type, status, VERSION, created_at, updated_at, first_published_at, published_at, closed_at, compensation_min, compensation_max, compensation_currency, compensation_period, compensation_tax_basis, compensation_bonus, create_request_id, create_request_hash, company_name,seniority,specialization)
     VALUES($1,
            $2,
            $3,
            $4,
            $5,
            $6,
            $7,
            $8,
            $9,
            $10,
            $11,
            $12,
            $13,
            $14,
            $15,
            $16,
            $17::numeric / 100,
            $18::numeric / 100,
            $19,
            $20,
            $21,
            $22,
            $25,
            $26,$27,$28,$29) RETURNING id)
INSERT INTO public.vacancy_skills(vacancy_id, skill_key, display_name)
SELECT inserted.id,
       skill.key,
       skill.name
FROM inserted
CROSS JOIN UNNEST($23::text[],$24::text[]) AS skill(KEY, name)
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
		requestID,
		requestHash, s.CompanyName, s.JobDescription.Seniority, s.JobDescription.Specialization)
	if postgres.IsUniqueViolation(err) {
		return fmt.Errorf("create vacancy: %w", domain.ErrConflict)
	}

	if err != nil {
		return repository.Errors.Translate("create vacancy", err)
	}

	return nil
}
