package preferences

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toDomain(m row) (*domain.Preferences, error) {
	var minimum, maximum domain.Amount
	if m.Minimum.Valid {
		v := domain.Amount{
			MinorUnits: m.Minimum.Int64,
			Specified:  true,
		}
		minimum = v
	}

	if m.Maximum.Valid {
		v := domain.Amount{
			MinorUnits: m.Maximum.Int64,
			Specified:  true,
		}
		maximum = v
	}

	return &domain.Preferences{
		CandidateID: m.CandidateID,

		Version:   m.Version,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,

		CareerPlan: domain.CareerPlan{
			DesiredRoles:       m.DesiredRoles,
			SeniorityLevels:    postgres.Choices[domain.SeniorityLevel](m.SeniorityLevels),
			EmploymentTypes:    postgres.Choices[domain.EmploymentType](m.EmploymentTypes),
			WorkFormats:        postgres.Choices[domain.WorkFormat](m.WorkFormats),
			PreferredLocations: m.PreferredLocations,
			Relocation:         pgutil.Relocation(m.WillingToRelocate),
			Compensation: domain.Compensation{
				Minimum:  minimum,
				Maximum:  maximum,
				Currency: m.Currency,
				Period:   domain.SalaryPeriod(m.Period),
			},
		},
	}, nil
}
