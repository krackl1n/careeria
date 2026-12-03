package vacancy

import (
	"github.com/jackc/pgx/v5/pgtype"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func values(s domain.Vacancy) []any {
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

	return []any{
		s.ID, s.CompanyID, s.AuthorID, s.JobDescription.Title, s.JobDescription.Description, string(s.JobDescription.WorkFormat), s.JobDescription.Location, s.JobDescription.RequiredExperience, s.JobDescription.EmploymentType,
		string(s.Status), s.Version, s.CreatedAt, s.UpdatedAt,
		pgtype.Timestamptz{
			Time:  s.FirstPublishedAt,
			Valid: !s.FirstPublishedAt.IsZero(),
		}, pgtype.Timestamptz{
			Time:  s.PublishedAt,
			Valid: !s.PublishedAt.IsZero(),
		}, pgtype.Timestamptz{
			Time:  s.ClosedAt,
			Valid: !s.ClosedAt.IsZero(),
		},
		minimum, maximum, currency, period, tax, bonus, keys, names,
	}
}
