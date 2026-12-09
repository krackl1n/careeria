package education

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	MaxNameLength   = 300
	MaxDegreeLength = 200
)

type Studies struct {
	Institution  string
	Program      string
	Degree       string
	FieldOfStudy string
	StartedOn    time.Time
	EndedOn      time.Time
}

type Education struct {
	ID          uuid.UUID
	CandidateID uuid.UUID
	Studies     Studies
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(id, candidateID uuid.UUID, record Studies, now time.Time) (*Education, error) {
	if value.IDs(id, candidateID) != nil || now.IsZero() {
		return nil, fmt.Errorf("%w: education requires valid identifiers and creation data", domain.ErrInvalid)
	}

	if err := record.Validate(); err != nil {
		return nil, err
	}

	return &Education{
		ID:          id,
		CandidateID: candidateID,
		Studies:     record,
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (a *Education) Complete(ended time.Time, now time.Time) error {
	if err := value.ValidateDate(ended); err != nil {
		return err
	}
	studies := a.Studies
	studies.EndedOn = ended
	return a.ReviseStudies(studies, now)
}

func (a *Education) ResumeStudies(now time.Time) error {
	studies := a.Studies
	studies.EndedOn = time.Time{}
	return a.ReviseStudies(studies, now)
}

func (d Studies) Validate() error {
	if !value.Text(d.Institution, MaxNameLength) {
		return fmt.Errorf("%w: institution is required and must fit the name limit", domain.ErrInvalid)
	}

	if len([]rune(d.Program)) > MaxNameLength {
		return fmt.Errorf("%w: program exceeds the name limit", domain.ErrInvalid)
	}

	if len([]rune(d.Degree)) > MaxDegreeLength {
		return fmt.Errorf("%w: degree exceeds the degree limit", domain.ErrInvalid)
	}

	if len([]rune(d.FieldOfStudy)) > MaxNameLength {
		return fmt.Errorf("%w: field of study exceeds the name limit", domain.ErrInvalid)
	}

	return value.Dates(d.StartedOn, d.EndedOn)
}

func (a *Education) ReviseStudies(details Studies, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if err := details.Validate(); err != nil {
		return err
	}

	a.Studies = details
	a.advance(now)
	return nil
}

func (a *Education) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Education) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Education) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: education version changed", domain.ErrConflict)
	}
	return nil
}

func (a *Education) RequireCandidate(candidateID uuid.UUID) error {
	if a.CandidateID != candidateID {
		return fmt.Errorf("%w: education belongs to another candidate", domain.ErrNotFound)
	}
	return nil
}
