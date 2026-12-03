package preferences

import (
	"time"
)

func (a *Preferences) Replace(expected int64, details Details, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	d, err := details.normalized()
	if err != nil {
		return err
	}
	a.state.Details = d
	a.state.Advance(now)
	return nil
}
