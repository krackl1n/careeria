package skillset

import (
	"time"
)

func (a *SkillSet) Replace(expected int64, skills []Skill, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	normalized, err := normalize(skills)
	if err != nil {
		return err
	}
	a.state.Skills = normalized
	a.state.Advance(now)
	return nil
}
