package resumepreference

import (
	"time"
)

func (a *Preference) Clear(expected int64, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.PrimaryResumeID == nil {
		return nil
	}
	a.state.PrimaryResumeID = nil
	a.state.Advance(now)
	return nil
}
