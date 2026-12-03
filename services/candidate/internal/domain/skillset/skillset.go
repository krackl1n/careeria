package skillset

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	CandidateID uuid.UUID
	Skills      []Skill
	value.Revision
}
type SkillSet struct{ state State }
