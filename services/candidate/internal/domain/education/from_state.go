package education

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*Education, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.ID, s.CandidateID) != nil || s.Details.Validate() != nil {
		return nil, domain.ErrInvalid
	}
	s = cloneState(s)
	return &Education{state: s}, nil
}
