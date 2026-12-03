package experience

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toDomain(m row) (*domain.Experience, error) {
	s := m.State
	s.Details.StartedOn = *pgutil.DomainDate(m.Start)
	s.Details.EndedOn = pgutil.DomainDate(m.End)
	return domain.FromState(s)
}
