package resumeversion

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (a *Version) Reject(expected int64, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Status == Rejected {
		return nil
	}
	if a.state.Status != Checking {
		return domain.ErrState
	}
	a.state.Status = Rejected
	a.state.Advance(now)
	return nil
}
