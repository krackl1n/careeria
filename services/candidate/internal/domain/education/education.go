package education

import (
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
	StartedOn    *value.Date
	EndedOn      *value.Date
}

type Education struct {
	ID          uuid.UUID
	CandidateID uuid.UUID
	Studies     Studies
	value.Revision
}

func New(id, candidateID uuid.UUID, record Studies, now time.Time) (*Education, error) {
	if value.IDs(id, candidateID) != nil || now.IsZero() {
		return nil, domain.ErrInvalid
	}

	if err := record.Validate(); err != nil {
		return nil, err
	}

	return &Education{
		ID:          id,
		CandidateID: candidateID,
		Studies:     copyStudies(record),
		Revision:    value.NewRevision(now),
	}, nil
}

func (a *Education) Complete(ended value.Date, now time.Time) error {
	studies := a.Studies
	studies.EndedOn = &ended
	return a.ReviseStudies(studies, now)
}

func (a *Education) ResumeStudies(now time.Time) error {
	studies := a.Studies
	studies.EndedOn = nil
	return a.ReviseStudies(studies, now)
}

func (d Studies) Validate() error {
	if !value.Text(d.Institution, MaxNameLength) {
		return domain.ErrInvalid
	}

	if len([]rune(d.Program)) > MaxNameLength {
		return domain.ErrInvalid
	}

	if len([]rune(d.Degree)) > MaxDegreeLength {
		return domain.ErrInvalid
	}

	if len([]rune(d.FieldOfStudy)) > MaxNameLength {
		return domain.ErrInvalid
	}

	return value.Dates(d.StartedOn, d.EndedOn)
}

func (a *Education) ReviseStudies(details Studies, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if err := details.Validate(); err != nil {
		return err
	}

	a.Studies = copyStudies(details)
	a.Advance(now)
	return nil
}

func copyStudies(d Studies) Studies {
	d.StartedOn = value.Clone(d.StartedOn)
	d.EndedOn = value.Clone(d.EndedOn)
	return d
}
