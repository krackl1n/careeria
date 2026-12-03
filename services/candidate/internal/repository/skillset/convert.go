package skillset

import (
	"encoding/json"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func toDomain(m row) (*domain.SkillSet, error) {
	s := m.State
	if err := json.Unmarshal(m.Collection, &s.Skills); err != nil {
		return nil, err
	}
	return domain.FromState(s)
}
