package candidateview

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

func toCard(m cardRow) view.Card {
	plan := preferences.CareerPlan{
		DesiredRoles:       m.DesiredRoles,
		SeniorityLevels:    m.SeniorityLevels,
		EmploymentTypes:    m.EmploymentTypes,
		WorkFormats:        m.WorkFormats,
		PreferredLocations: m.PreferredLocations,
		WillingToRelocate:  m.WillingToRelocate,
		Compensation: preferences.Compensation{
			Currency: m.Currency,
			Period:   m.Period,
		},
	}
	if m.Minimum.Valid {
		v := preferences.Amount(m.Minimum.Int64)
		plan.Compensation.Minimum = &v
	}

	if m.Maximum.Valid {
		v := preferences.Amount(m.Maximum.Int64)
		plan.Compensation.Maximum = &v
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
