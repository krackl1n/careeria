package preferences

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*Preferences, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.CandidateID) != nil {
		return nil, domain.ErrInvalid
	}
	d, err := s.Details.normalized()
	if err != nil {
		return nil, err
	}
	s.Details = d
	s = cloneState(s)
	return &Preferences{state: s}, nil
}
