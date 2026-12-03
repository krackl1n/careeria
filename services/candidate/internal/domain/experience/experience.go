package experience

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	MaxNameLength        = 300
	MaxDescriptionLength = 10000
)

type Employment struct {
	CompanyName string
	Title       string
	Description string
	CompanyID   *uuid.UUID
	StartedOn   value.Date
	EndedOn     *value.Date
}

type Experience struct {
	ID          uuid.UUID
	CandidateID uuid.UUID
	Employment  Employment
	value.Revision
}

func New(id, candidateID uuid.UUID, record Employment, now time.Time) (*Experience, error) {
	if value.IDs(id, candidateID) != nil || now.IsZero() {
		return nil, domain.ErrInvalid
	}

	if err := record.Validate(); err != nil {
		return nil, err
	}

	return &Experience{
		ID:          id,
		CandidateID: candidateID,
		Employment:  copyEmployment(record),
		Revision:    value.NewRevision(now),
	}, nil
}

func (a *Experience) ChangeEmployer(name string, companyID *uuid.UUID, now time.Time) error {
	employment := a.Employment
	employment.CompanyName = name
	employment.CompanyID = companyID
	return a.CorrectEmployment(employment, now)
}

func (a *Experience) ChangeRole(title, description string, now time.Time) error {
	employment := a.Employment
	employment.Title = title
	employment.Description = description
	return a.CorrectEmployment(employment, now)
}

func (a *Experience) Finish(ended value.Date, now time.Time) error {
	employment := a.Employment
	employment.EndedOn = &ended
	return a.CorrectEmployment(employment, now)
}

func (a *Experience) Continue(now time.Time) error {
	employment := a.Employment
	employment.EndedOn = nil
	return a.CorrectEmployment(employment, now)
}

func (d Employment) Validate() error {
	if !value.Text(d.CompanyName, MaxNameLength) {
		return domain.ErrInvalid
	}

	if !value.Text(d.Title, MaxNameLength) {
		return domain.ErrInvalid
	}

	if len([]rune(d.Description)) > MaxDescriptionLength {
		return domain.ErrInvalid
	}

	if d.CompanyID != nil && *d.CompanyID == uuid.Nil {
		return domain.ErrInvalid
	}

	return value.Dates(&d.StartedOn, d.EndedOn)
}

func (a *Experience) CorrectEmployment(details Employment, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if err := details.Validate(); err != nil {
		return err
	}

	a.Employment = copyEmployment(details)
	a.Advance(now)
	return nil
}

func copyEmployment(d Employment) Employment {
	d.CompanyID = value.Clone(d.CompanyID)
	d.EndedOn = value.Clone(d.EndedOn)
	return d
}
