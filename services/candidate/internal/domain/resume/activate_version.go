package resume

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

// The use case guards Resume, Version and primary preference in the same transaction.
func (a *Resume) ActivateVersion(expected int64, version *resumeversion.Version, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if a.state.Lifecycle != Active || version == nil {
		return domain.ErrState
	}
	v := version.Snapshot()
	if v.ResumeID != a.state.ID || v.Status != resumeversion.Ready {
		return domain.ErrState
	}
	if a.state.ActiveVersionID != nil && *a.state.ActiveVersionID == v.ID {
		return nil
	}
	a.state.ActiveVersionID = value.Clone(&v.ID)
	a.state.Advance(now)
	return nil
}
