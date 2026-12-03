package skillset

import (
	"strings"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const MaxSkills = 100

type Skill struct{ Key, DisplayName, SelfAssessedLevel string }

func normalize(input []Skill) ([]Skill, error) {
	if len(input) > MaxSkills {
		return nil, domain.ErrInvalid
	}
	out := append([]Skill(nil), input...)
	seen := map[string]bool{}
	for i := range out {
		s := &out[i]
		s.Key = strings.ToLower(strings.TrimSpace(s.Key))
		s.DisplayName = strings.TrimSpace(s.DisplayName)
		if !value.Text(s.Key, 100) || !value.Text(s.DisplayName, 200) || seen[s.Key] {
			return nil, domain.ErrInvalid
		}
		switch s.SelfAssessedLevel {
		case "", "BEGINNER", "INTERMEDIATE", "ADVANCED", "EXPERT":
		default:
			return nil, domain.ErrInvalid
		}
		seen[s.Key] = true
	}
	return out, nil
}
