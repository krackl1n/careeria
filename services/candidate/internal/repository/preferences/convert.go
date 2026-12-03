package preferences

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func toDomain(m row) (*domain.Preferences, error) {
	var minimum, maximum *domain.Amount
	if m.Minimum.Valid {
		v := domain.Amount(m.Minimum.Int64)
		minimum = &v
	}

	if m.Maximum.Valid {
		v := domain.Amount(m.Maximum.Int64)
		maximum = &v
	}

	return &domain.Preferences{
		CandidateID: m.CandidateID,
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		CareerPlan: domain.CareerPlan{
			DesiredRoles:       m.DesiredRoles,
			SeniorityLevels:    m.SeniorityLevels,
			EmploymentTypes:    m.EmploymentTypes,
			WorkFormats:        m.WorkFormats,
			PreferredLocations: m.PreferredLocations,
			WillingToRelocate:  m.WillingToRelocate,
			Compensation: domain.Compensation{
				Minimum:  minimum,
				Maximum:  maximum,
				Currency: m.Currency,
				Period:   m.Period,
			},
		},
	}, nil
}
