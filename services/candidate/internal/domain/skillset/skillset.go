package skillset

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Skill struct {
	Key               string
	DisplayName       string
	SelfAssessedLevel Level
}

type SkillSet struct {
	CandidateID uuid.UUID
	Skills      []Skill
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(candidateID uuid.UUID, now time.Time) (*SkillSet, error) {
	if value.IDs(candidateID) != nil || now.IsZero() {
		return nil, fmt.Errorf("%w: skillset requires valid identifiers and creation data", domain.ErrInvalid)
	}

	return &SkillSet{
		CandidateID: candidateID,
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (a *SkillSet) SetSkills(skills []Skill, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	normalized, err := normalize(skills)
	if err != nil {
		return err
	}

	a.Skills = normalized
	a.advance(now)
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
			return nil, fmt.Errorf("%w: skill requires a unique key and a display name within the text limits", domain.ErrInvalid)
		}

		if err := s.SelfAssessedLevel.Validate(); err != nil {
			return nil, err
		}

		seen[s.Key] = true
	}

	return out, nil
}

func (a *SkillSet) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *SkillSet) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *SkillSet) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: skillset version changed", domain.ErrConflict)
	}
	return nil
}
