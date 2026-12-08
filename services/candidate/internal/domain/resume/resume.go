package resume

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Resume struct {
	ID              uuid.UUID
	CandidateID     uuid.UUID
	Title           string
	Language        string
	Lifecycle       Lifecycle
	ActiveVersionID *uuid.UUID
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func New(id, candidateID uuid.UUID, title, language string, now time.Time) (*Resume, error) {
	if value.IDs(id, candidateID) != nil || now.IsZero() || !value.Text(title, 200) || len(language) > 35 {
		return nil, fmt.Errorf("%w: resume requires valid identifiers and creation data", domain.ErrInvalid)
	}

	return &Resume{
		ID:          id,
		CandidateID: candidateID,
		Title:       title,
		Language:    language,
		Lifecycle:   Active,
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (a *Resume) ActivateVersion(version *resumeversion.Version, now time.Time) error {
	if err := a.checkChange(now); err != nil {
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

	id := v.ID
	a.ActiveVersionID = &id
	a.advance(now)
	return nil
}

func (a *Resume) BeginVersion(lastOrdinal int32, now time.Time) (int32, error) {
	if err := a.checkChange(now); err != nil {
		return 0, err
	}

	if a.Lifecycle != Active {
		return 0, domain.ErrState
	}

	if lastOrdinal < 0 || lastOrdinal == math.MaxInt32 {
		return 0, domain.ErrInvalid
	}

	a.advance(now)
	return lastOrdinal + 1, nil
}

func (a *Resume) Delete(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Lifecycle == Deleted {
		return nil
	}

	a.Lifecycle = Deleted
	a.ActiveVersionID = nil
	a.advance(now)
	return nil
}

func (a *Resume) Rename(title string, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Lifecycle != Active {
		return domain.ErrState
	}

	if !value.Text(title, 200) {
		return fmt.Errorf("%w: resume title is required and must contain at most 200 characters", domain.ErrInvalid)
	}

	a.Title = title
	a.advance(now)
	return nil
}

func (a *Resume) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Resume) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Resume) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: resume version changed", domain.ErrConflict)
	}
	return nil
}

func (a *Resume) RequireCandidate(candidateID uuid.UUID) error {
	if a.CandidateID != candidateID {
		return fmt.Errorf("%w: resume belongs to another candidate", domain.ErrNotFound)
	}
	return nil
}

func (a *Resume) RequireActive() error {
	if a.Lifecycle != Active {
		return fmt.Errorf("%w: resume is deleted", domain.ErrState)
	}
	return nil
}

func (a *Resume) ActiveVersion() (uuid.UUID, error) {
	if err := a.RequireActive(); err != nil {
		return uuid.Nil, err
	}
	if a.ActiveVersionID == nil {
		return uuid.Nil, fmt.Errorf("%w: resume has no active document", domain.ErrState)
	}
	return *a.ActiveVersionID, nil
}
