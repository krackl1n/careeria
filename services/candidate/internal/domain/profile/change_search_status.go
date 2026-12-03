package profile

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (a *Profile) ChangeSearchStatus(expected int64, status SearchStatus, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle != Active {
		return domain.ErrState
	}
	if !status.Valid() {
		return domain.ErrInvalid
	}
	a.state.SearchStatus = status
	a.state.Advance(now)
	return nil
}
