package profile

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func toDomain(m row) (*domain.Profile, error) {
	links := make([]domain.Link, len(m.LinkLabels))
	for i := range links {
		links[i] = domain.Link{
			Label: m.LinkLabels[i],
			URL:   m.LinkURLs[i],
		}
	}

	return &domain.Profile{
		ID:                m.ID,
		IdentityID:        m.IdentityID,
		Lifecycle:         domain.Lifecycle(m.Lifecycle),
		SearchStatus:      domain.SearchStatus(m.SearchStatus),
		Visibility:        domain.Visibility(m.Visibility),
		ContactVisibility: domain.ContactVisibility(m.ContactVisibility),
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Presentation: domain.Presentation{
			DisplayName: m.DisplayName,
			Headline:    m.Headline,
			About:       m.About,
			Location:    m.Location,
			Timezone:    m.Timezone,
			Links:       links,
		},
	}, nil
}
