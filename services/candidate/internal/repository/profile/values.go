package profile

import domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"

func values(s domain.Profile) ([]any, error) {
	labels := make([]string, len(s.Presentation.Links))
	urls := make([]string, len(s.Presentation.Links))
	for i, link := range s.Presentation.Links {
		labels[i] = link.Label
		urls[i] = link.URL
	}

	return []any{s.ID, s.IdentityID, s.Presentation.DisplayName, s.Presentation.Headline, s.Presentation.About, s.Presentation.Location, s.Presentation.Timezone, s.Lifecycle, s.SearchStatus, s.Visibility, s.ContactVisibility, s.Version, s.CreatedAt, s.UpdatedAt, labels, urls}, nil
}
