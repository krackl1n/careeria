package resumepreference

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Preference struct {
	CandidateID     uuid.UUID
	PrimaryResumeID *uuid.UUID
	value.Revision
}

func New(candidateID uuid.UUID, now time.Time) (*Preference, error) {
	if value.IDs(candidateID) != nil || now.IsZero() {
		return nil, domain.ErrInvalid
	}

	return &Preference{
		CandidateID: candidateID,
		Revision:    value.NewRevision(now),
	}, nil
}

func (a *Preference) Clear(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.PrimaryResumeID == nil {
		return nil
	}

	a.PrimaryResumeID = nil
	a.Advance(now)
	return nil
}

func (a *Preference) SetPrimary(r *resume.Resume, v *resumeversion.Version, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if r == nil || v == nil {
		return domain.ErrState
	}

	rs, vs := (*r), (*v)
	if rs.CandidateID != a.CandidateID || rs.Lifecycle != resume.Active || rs.ActiveVersionID == nil || *rs.ActiveVersionID != vs.ID || vs.ResumeID != rs.ID || vs.Status != resumeversion.Ready {
		return domain.ErrState
	}

	if a.PrimaryResumeID != nil && *a.PrimaryResumeID == rs.ID {
		return nil
	}

	a.PrimaryResumeID = value.Clone(&rs.ID)
	a.Advance(now)
	return nil
}
