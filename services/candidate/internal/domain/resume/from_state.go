package resume

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*Resume, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.ID, s.CandidateID) != nil || !value.Text(s.Title, 200) || len(s.Language) > 35 {
		return nil, domain.ErrInvalid
	}
	if s.Lifecycle != Active && s.Lifecycle != Deleted {
		return nil, domain.ErrInvalid
	}
	if s.ActiveVersionID != nil && (*s.ActiveVersionID == uuid.Nil || s.Lifecycle == Deleted) {
		return nil, domain.ErrInvalid
	}
	s = cloneState(s)
	return &Resume{state: s}, nil
}
