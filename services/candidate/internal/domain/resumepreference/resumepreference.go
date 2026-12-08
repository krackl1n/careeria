package resumepreference

import (
	"fmt"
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
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func New(candidateID uuid.UUID, now time.Time) (*Preference, error) {
	if value.IDs(candidateID) != nil || now.IsZero() {
		return nil, fmt.Errorf("%w: resumepreference requires valid identifiers and creation data", domain.ErrInvalid)
	}

	return &Preference{
		CandidateID: candidateID,
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (a *Preference) Clear(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.PrimaryResumeID == nil {
		return nil
	}

	a.PrimaryResumeID = nil
	a.advance(now)
	return nil
}

func (a *Preference) SetPrimary(r *resume.Resume, v *resumeversion.Version, now time.Time) error {
	if err := a.checkChange(now); err != nil {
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

	id := rs.ID
	a.PrimaryResumeID = &id
	a.advance(now)
	return nil
}

func (a *Preference) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Preference) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Preference) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: resumepreference version changed", domain.ErrConflict)
	}
	return nil
}

func (a *Preference) RemoveResume(id uuid.UUID, now time.Time) error {
	if a.PrimaryResumeID == nil || *a.PrimaryResumeID != id {
		return nil
	}
	return a.Clear(now)
}
