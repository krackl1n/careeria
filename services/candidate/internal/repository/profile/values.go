package profile

import (
	"encoding/json"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func values(s domain.State) ([]any, error) {
	collection, err := json.Marshal(s.Details.Links)
	if err != nil {
		return nil, err
	}
	if string(collection) == "null" {
		collection = []byte("[]")
	}
	return []any{s.ID, s.IdentityID, s.Details.DisplayName, s.Details.Headline, s.Details.About, s.Details.Location, s.Details.Timezone, s.Lifecycle, s.SearchStatus, s.Visibility, s.ContactVisibility, s.Version, s.CreatedAt, s.UpdatedAt, collection}, nil
}
