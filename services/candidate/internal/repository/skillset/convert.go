package skillset

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func toDomain(m row) (*domain.SkillSet, error) {
	skills := make([]domain.Skill, len(m.Keys))
	for i := range skills {
		skills[i] = domain.Skill{
			Key:               m.Keys[i],
			DisplayName:       m.DisplayNames[i],
			SelfAssessedLevel: m.Levels[i],
		}
	}

	return &domain.SkillSet{
		CandidateID: m.CandidateID,
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Skills: skills,
	}, nil
}
