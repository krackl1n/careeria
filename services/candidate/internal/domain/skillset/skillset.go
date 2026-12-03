package skillset

import (
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Skill struct {
	Key               string
	DisplayName       string
	SelfAssessedLevel string
}

type SkillSet struct {
	CandidateID uuid.UUID
	Skills      []Skill
	value.Revision
}

func New(candidateID uuid.UUID, now time.Time) (*SkillSet, error) {
	if value.IDs(candidateID) != nil || now.IsZero() {
		return nil, domain.ErrInvalid
	}

	return &SkillSet{
		CandidateID: candidateID,
		Revision:    value.NewRevision(now),
	}, nil
}

func (a *SkillSet) SetSkills(skills []Skill, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	normalized, err := normalize(skills)
	if err != nil {
		return err
	}

	a.Skills = normalized
	a.Advance(now)
	return nil
}

func normalize(input []Skill) ([]Skill, error) {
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

type Config struct{ MaxSkills int }

func (c Config) Validate() error {
	if c.MaxSkills < 1 {
		return domain.ErrInvalid
	}

	return nil
}
