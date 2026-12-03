package resumepreference

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

// SetPrimary checks domain facts; the use case must guard these aggregates atomically.
func (a *Preference) SetPrimary(expected int64, r *resume.Resume, v *resumeversion.Version, now time.Time) error {
	if err := a.state.Check(expected, now); err != nil {
		return err
	}
	if r == nil || v == nil {
		return domain.ErrState
	}
	rs, vs := r.Snapshot(), v.Snapshot()
	if rs.CandidateID != a.state.CandidateID || rs.Lifecycle != resume.Active || rs.ActiveVersionID == nil || *rs.ActiveVersionID != vs.ID || vs.ResumeID != rs.ID || vs.Status != resumeversion.Ready {
		return domain.ErrState
	}
	if a.state.PrimaryResumeID != nil && *a.state.PrimaryResumeID == rs.ID {
		return nil
	}
	a.state.PrimaryResumeID = value.Clone(&rs.ID)
	a.state.Advance(now)
	return nil
}
