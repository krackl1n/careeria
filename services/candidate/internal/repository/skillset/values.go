package skillset

import domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"

func values(s domain.SkillSet) ([]any, error) {
	keys := make([]string, len(s.Skills))
	names := make([]string, len(s.Skills))
	levels := make([]string, len(s.Skills))
	for i, skill := range s.Skills {
		keys[i] = skill.Key
		names[i] = skill.DisplayName
		levels[i] = skill.SelfAssessedLevel
	}

	return []any{s.CandidateID, s.Version, s.CreatedAt, s.UpdatedAt, keys, names, levels}, nil
}
