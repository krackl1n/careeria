package candidateview

import (
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toCard(m cardRow) view.Card {
	plan := preferences.CareerPlan{
		DesiredRoles:       m.DesiredRoles,
		SeniorityLevels:    postgres.Choices[preferences.SeniorityLevel](m.SeniorityLevels),
		EmploymentTypes:    postgres.Choices[preferences.EmploymentType](m.EmploymentTypes),
		WorkFormats:        postgres.Choices[preferences.WorkFormat](m.WorkFormats),
		PreferredLocations: m.PreferredLocations,
		Relocation:         pgutil.Relocation(m.WillingToRelocate),
		Compensation: preferences.Compensation{
			Currency: m.Currency,
			Period:   preferences.SalaryPeriod(m.Period),
		},
	}
	if m.Minimum.Valid {
		v := preferences.Amount{
			MinorUnits: m.Minimum.Int64,
			Specified:  true,
		}
		plan.Compensation.Minimum = v
	}

	if m.Maximum.Valid {
		v := preferences.Amount{
			MinorUnits: m.Maximum.Int64,
			Specified:  true,
		}
		plan.Compensation.Maximum = v
	}

	return view.Card{
		CandidateID: m.CandidateID,
		CreatedAt:   m.CreatedAt,
		Details: profile.Presentation{
			DisplayName: m.DisplayName,
			Headline:    m.Headline,
			About:       m.About,
			Location:    m.Location,
			Timezone:    m.Timezone,
		},
		SearchStatus: profile.SearchStatus(m.SearchStatus),
		Preferences:  plan,
	}
}
