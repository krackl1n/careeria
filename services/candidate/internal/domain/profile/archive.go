package profile

import (
	"time"
)

func (a *Profile) Archive(expected int64, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle == Archived {
		return nil
	}
	a.state.Lifecycle = Archived
	a.state.Visibility = Private
	a.state.ContactVisibility = Hidden
	a.state.SearchStatus = NotLooking
	a.state.Advance(now)
	return nil
}
