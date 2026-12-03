package preferences

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

func toDomain(m row) (*domain.Preferences, error) {
	s := m.State
	if m.Minimum != nil {
		v := domain.Amount(*m.Minimum)
		s.Details.Compensation.Minimum = &v
	}
	if m.Maximum != nil {
		v := domain.Amount(*m.Maximum)
		s.Details.Compensation.Maximum = &v
	}
	return domain.FromState(s)
}
