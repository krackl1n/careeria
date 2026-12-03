package skillset

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func FromState(s State) (*SkillSet, error) {
	if err := s.Revision.Validate(); err != nil {
		return nil, err
	}
	if value.IDs(s.CandidateID) != nil {
		return nil, domain.ErrInvalid
	}
	skills, err := normalize(s.Skills)
	if err != nil {
		return nil, err
	}
	s.Skills = skills
	s = cloneState(s)
	return &SkillSet{state: s}, nil
}
