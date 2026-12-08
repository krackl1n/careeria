package experience

import (
	"fmt"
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
	CompanyID   uuid.UUID
	StartedOn   time.Time
	EndedOn     time.Time
}

type Experience struct {
	ID          uuid.UUID
	CandidateID uuid.UUID
	Employment  Employment
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(id, candidateID uuid.UUID, record Employment, now time.Time) (*Experience, error) {
	if value.IDs(id, candidateID) != nil || now.IsZero() {
		return nil, fmt.Errorf("%w: experience requires valid identifiers and creation data", domain.ErrInvalid)
	}

	if err := record.Validate(); err != nil {
		return nil, err
	}

	return &Experience{
		ID:          id,
		CandidateID: candidateID,
		Employment:  record,
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (a *Experience) ChangeEmployer(name string, companyID uuid.UUID, now time.Time) error {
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

func (a *Experience) Finish(ended time.Time, now time.Time) error {
	if err := value.ValidateDate(ended); err != nil {
		return err
	}
	employment := a.Employment
	employment.EndedOn = ended
	return a.CorrectEmployment(employment, now)
}

func (a *Experience) Continue(now time.Time) error {
	employment := a.Employment
	employment.EndedOn = time.Time{}
	return a.CorrectEmployment(employment, now)
}

func (d Employment) Validate() error {
	if !value.Text(d.CompanyName, MaxNameLength) {
		return fmt.Errorf("%w: employer name is required and must fit the name limit", domain.ErrInvalid)
	}

	if !value.Text(d.Title, MaxNameLength) {
		return fmt.Errorf("%w: job title is required and must fit the name limit", domain.ErrInvalid)
	}

	if len([]rune(d.Description)) > MaxDescriptionLength {
		return fmt.Errorf("%w: employment description exceeds the text limit", domain.ErrInvalid)
	}

	if err := value.ValidateDate(d.StartedOn); err != nil {
		return fmt.Errorf("employment start: %w", err)
	}
	return value.Dates(d.StartedOn, d.EndedOn)
}

func (a *Experience) CorrectEmployment(details Employment, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if err := details.Validate(); err != nil {
		return err
	}

	a.Employment = details
	a.advance(now)
	return nil
}

func (a *Experience) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Experience) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Experience) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: experience version changed", domain.ErrConflict)
	}
	return nil
}

func (a *Experience) RequireCandidate(candidateID uuid.UUID) error {
	if a.CandidateID != candidateID {
		return fmt.Errorf("%w: experience belongs to another candidate", domain.ErrNotFound)
	}
	return nil
}
