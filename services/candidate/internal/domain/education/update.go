package education

import (
	"time"
)

func (a *Education) Update(expected int64, details Details, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if err := details.Validate(); err != nil {
		return err
	}
	a.state.Details = cloneDetails(details)
	a.state.Advance(now)
	return nil
}
