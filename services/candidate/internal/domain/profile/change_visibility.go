package profile

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (a *Profile) ChangeVisibility(expected int64, visibility Visibility, contacts ContactVisibility, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle != Active {
		return domain.ErrState
	}
	if !visibility.Valid() || !contacts.Valid() {
		return domain.ErrInvalid
	}
	a.state.Visibility = visibility
	a.state.ContactVisibility = contacts
	a.state.Advance(now)
	return nil
}
