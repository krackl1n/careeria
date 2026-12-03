package profile

import (
	"encoding/json"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func toDomain(m row) (*domain.Profile, error) {
	s := m.State
	if err := json.Unmarshal(m.Collection, &s.Details.Links); err != nil {
		return nil, err
	}
	return domain.FromState(s)
}
