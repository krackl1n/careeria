package resume

import (
	"math"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	Active  Lifecycle = "ACTIVE"
	Deleted Lifecycle = "DELETED"
)

type Lifecycle string

type Resume struct {
	ID              uuid.UUID
	CandidateID     uuid.UUID
	Title           string
	Language        string
	Lifecycle       Lifecycle
	ActiveVersionID *uuid.UUID
	value.Revision
}

func New(id, candidateID uuid.UUID, title, language string, now time.Time) (*Resume, error) {
	if value.IDs(id, candidateID) != nil || now.IsZero() || !value.Text(title, 200) || len(language) > 35 {
		return nil, domain.ErrInvalid
	}

	return &Resume{
		ID:          id,
		CandidateID: candidateID,
		Title:       title,
		Language:    language,
		Lifecycle:   Active,
		Revision:    value.NewRevision(now),
	}, nil
}

func (a *Resume) ActivateVersion(version *resumeversion.Version, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active || version == nil {
		return domain.ErrState
	}

	v := (*version)
	if v.ResumeID != a.ID || v.Status != resumeversion.Ready {
		return domain.ErrState
	}

	if a.ActiveVersionID != nil && *a.ActiveVersionID == v.ID {
		return nil
	}

	a.ActiveVersionID = value.Clone(&v.ID)
	a.Advance(now)
	return nil
}

func (a *Resume) BeginVersion(lastOrdinal int32, now time.Time) (int32, error) {
	if err := a.CheckChange(now); err != nil {
		return 0, err
	}

	if a.Lifecycle != Active {
		return 0, domain.ErrState
	}

	if lastOrdinal < 0 || lastOrdinal == math.MaxInt32 {
		return 0, domain.ErrInvalid
	}

	a.Advance(now)
	return lastOrdinal + 1, nil
}

func (a *Resume) Delete(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle == Deleted {
		return nil
	}

	a.Lifecycle = Deleted
	a.ActiveVersionID = nil
	a.Advance(now)
	return nil
}

func (a *Resume) Rename(title string, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if !value.Text(title, 200) {
		return domain.ErrInvalid
	}

	a.Title = title
	a.Advance(now)
	return nil
}
