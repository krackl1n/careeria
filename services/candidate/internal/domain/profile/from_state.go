package profile

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*Profile, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.ID, s.IdentityID) != nil || s.Details.Validate() != nil {
		return nil, domain.ErrInvalid
	}
	if s.Lifecycle != Active && s.Lifecycle != Archived {
		return nil, domain.ErrInvalid
	}
	if !s.SearchStatus.Valid() || !s.Visibility.Valid() || !s.ContactVisibility.Valid() {
		return nil, domain.ErrInvalid
	}
	if s.Lifecycle == Archived && (s.SearchStatus != NotLooking || s.Visibility != Private || s.ContactVisibility != Hidden) {
		return nil, domain.ErrState
	}
	s = cloneState(s)
	return &Profile{state: s}, nil
}
