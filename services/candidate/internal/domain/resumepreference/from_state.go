package resumepreference

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*Preference, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.CandidateID) != nil || (s.PrimaryResumeID != nil && *s.PrimaryResumeID == uuid.Nil) {
		return nil, domain.ErrInvalid
	}
	s = cloneState(s)
	return &Preference{state: s}, nil
}
