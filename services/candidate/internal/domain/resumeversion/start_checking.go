package resumeversion

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func (a *Version) StartChecking(expected int64, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Status == Checking {
		return nil
	}
	if a.state.Status != Uploading || a.state.FileID == nil {
		return domain.ErrState
	}
	a.state.Status = Checking
	a.state.Advance(now)
	return nil
}
