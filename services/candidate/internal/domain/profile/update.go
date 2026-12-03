package profile

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (a *Profile) Update(expected int64, details Details, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle != Active {
		return domain.ErrState
	}
	if err := details.Validate(); err != nil {
		return err
	}
	details.Links = append([]Link(nil), details.Links...)
	a.state.Details = details
	a.state.Advance(now)
	return nil
}
