package resumeversion

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

// MarkReady accepts verified metadata only after a successful File Service check.
func (a *Version) MarkReady(expected int64, metadata Metadata, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Status != Checking || a.state.FileID == nil {
		return domain.ErrState
	}
	if err := metadata.Validate(); err != nil {
		return err
	}
	a.state.Verified = value.Clone(&metadata)
	t := now.UTC()
	a.state.ReadyAt = &t
	a.state.Status = Ready
	a.state.Advance(now)
	return nil
}
