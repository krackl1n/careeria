package vacancy

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrPermissionDenied         = errors.New("vacancy access denied")
	ErrUnauthenticated          = errors.New("authenticated principal is required")
	ErrAuthorizationUnavailable = errors.New("authorization service unavailable")
)

const (
	TaxGross TaxBasis = "GROSS"
	TaxNet   TaxBasis = "NET"
)

const maxAmount Amount = 999_999_999_999_999_999

var currencyCode = regexp.MustCompile("^[A-Z]{3}$")

const (
	WorkOffice WorkFormat = "OFFICE"
	WorkRemote WorkFormat = "REMOTE"
	WorkHybrid WorkFormat = "HYBRID"
)

var (
	ErrNotFound          = errors.New("vacancy not found")
	ErrConflict          = errors.New("vacancy conflict")
	ErrInvalidVacancy    = errors.New("invalid vacancy")
	ErrInvalidDetails    = errors.New("invalid vacancy details")
	ErrNotPublishable    = errors.New("vacancy is not ready for publication")
	ErrInvalidTransition = errors.New("operation is not allowed in the current vacancy status")
	ErrVersionConflict   = errors.New("vacancy version conflict")
)

const (
	StatusDraft     Status = "DRAFT"
	StatusPublished Status = "PUBLISHED"
	StatusArchived  Status = "ARCHIVED"
	StatusClosed    Status = "CLOSED"
)

type TaxBasis string

type Amount int64

type Compensation struct {
	Minimum  *Amount
	Maximum  *Amount
	Currency string
	Period   string
	TaxBasis TaxBasis
	Bonus    *string
}

type WorkFormat string

type SkillRequirement struct {
	Key         string
	DisplayName string
}

type JobDescription struct {
	Title              string
	Description        string
	WorkFormat         WorkFormat
	Location           *string
	RequiredExperience *string
	EmploymentType     *string
	Compensation       *Compensation
	Skills             []SkillRequirement
}

type Status string

type Vacancy struct {
	ID               uuid.UUID
	CompanyID        uuid.UUID
	AuthorID         uuid.UUID
	JobDescription   JobDescription
	Status           Status
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	FirstPublishedAt time.Time
	PublishedAt      time.Time
	ClosedAt         time.Time
}

func NewDraft(id, companyID, authorID uuid.UUID, description JobDescription, now time.Time) (*Vacancy, error) {
	if id == uuid.Nil || companyID == uuid.Nil || authorID == uuid.Nil || now.IsZero() {
		return nil, ErrInvalidVacancy
	}

	description, err := description.normalized()
	if err != nil {
		return nil, err
	}

	return &Vacancy{
		ID:             id,
		CompanyID:      companyID,
		AuthorID:       authorID,
		JobDescription: description,
		Status:         StatusDraft,
		Version:        1,
		CreatedAt:      now.UTC(),
		UpdatedAt:      now.UTC(),
	}, nil
}

func (v *Vacancy) ReviseDescription(details JobDescription, now time.Time) error {
	if err := v.checkChange(now); err != nil {
		return err
	}

	if v.Status == StatusClosed {
		return ErrInvalidTransition
	}

	next, err := details.normalized()
	if err != nil {
		return err
	}

	if v.Status == StatusPublished {
		if err := next.validatePublication(); err != nil {
			return err
		}
	}

	v.JobDescription = next
	v.touch(now)
	return nil
}

func (v *Vacancy) Publish(now time.Time) error {
	return v.transition(StatusDraft, StatusPublished, now)
}

func (v *Vacancy) Archive(now time.Time) error {
	return v.transition(StatusPublished, StatusArchived, now)
}

func (v *Vacancy) Reactivate(now time.Time) error {
	return v.transition(StatusArchived, StatusPublished, now)
}

func (v *Vacancy) Close(now time.Time) error {
	return v.transition(StatusPublished, StatusClosed, now)
}

func (v *Vacancy) Rename(title string, now time.Time) error {
	d := v.JobDescription
	d.Title = title
	return v.ReviseDescription(d, now)
}

func (v *Vacancy) DescribeRole(description string, now time.Time) error {
	d := v.JobDescription
	d.Description = description
	return v.ReviseDescription(d, now)
}

func (v *Vacancy) SetWorkingConditions(format WorkFormat, location, experience, employment *string, now time.Time) error {
	d := v.JobDescription
	d.WorkFormat = format
	d.Location = location
	d.RequiredExperience = experience
	d.EmploymentType = employment
	return v.ReviseDescription(d, now)
}

func (v *Vacancy) OfferCompensation(compensation *Compensation, now time.Time) error {
	d := v.JobDescription
	d.Compensation = compensation
	return v.ReviseDescription(d, now)
}

func (v *Vacancy) RequireSkills(skills []SkillRequirement, now time.Time) error {
	d := v.JobDescription
	d.Skills = skills
	return v.ReviseDescription(d, now)
}

func (c *Compensation) copy() *Compensation {
	if c == nil {
		return nil
	}

	copy := *c
	copy.Minimum = copyPtr(c.Minimum)
	copy.Maximum = copyPtr(c.Maximum)
	copy.Bonus = copyPtr(c.Bonus)
	return &copy
}

func (c *Compensation) validate() error {
	if c == nil {
		return nil
	}

	for _, amount := range []*Amount{c.Minimum, c.Maximum} {
		if amount != nil && (*amount < 0 || *amount > maxAmount) {
			return fmt.Errorf("%w: compensation amount exceeds the allowed range", ErrInvalidDetails)
		}
	}

	if c.Minimum != nil && c.Maximum != nil && *c.Minimum > *c.Maximum {
		return fmt.Errorf("%w: minimum compensation exceeds maximum", ErrInvalidDetails)
	}

	if c.Currency != "" && !currencyCode.MatchString(c.Currency) {
		return fmt.Errorf("%w: currency must be a three-letter uppercase code", ErrInvalidDetails)
	}

	if (c.Minimum != nil || c.Maximum != nil) && (c.Currency == "" || strings.TrimSpace(c.Period) == "") {
		return fmt.Errorf("%w: compensation amount requires a currency and period", ErrInvalidDetails)
	}

	switch c.TaxBasis {
	case "", TaxGross, TaxNet:
		return nil
	default:
		return fmt.Errorf("%w: unknown tax basis %q", ErrInvalidDetails, c.TaxBasis)
	}
}

func copyPtr[T any](value *T) *T {
	if value == nil {
		return nil
	}

	v := *value
	return &v
}

func (d JobDescription) copy() JobDescription {
	d.Location = copyPtr(d.Location)
	d.RequiredExperience = copyPtr(d.RequiredExperience)
	d.EmploymentType = copyPtr(d.EmploymentType)
	d.Compensation = d.Compensation.copy()
	d.Skills = slices.Clone(d.Skills)
	return d
}

func (d JobDescription) normalized() (JobDescription, error) {
	d = d.copy()
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		return JobDescription{}, fmt.Errorf("%w: title is required", ErrInvalidDetails)
	}

	switch d.WorkFormat {
	case WorkOffice, WorkRemote, WorkHybrid:
	default:
		return JobDescription{}, fmt.Errorf("%w: unknown work format %q", ErrInvalidDetails, d.WorkFormat)
	}

	if err := d.Compensation.validate(); err != nil {
		return JobDescription{}, err
	}

	keys := make(map[string]struct{}, len(d.Skills))
	for i := range d.Skills {
		skill := &d.Skills[i]
		skill.Key = strings.ToLower(strings.TrimSpace(skill.Key))
		skill.DisplayName = strings.TrimSpace(skill.DisplayName)
		if skill.Key == "" || skill.DisplayName == "" {
			return JobDescription{}, fmt.Errorf("%w: skill key and display name are required", ErrInvalidDetails)
		}

		if _, exists := keys[skill.Key]; exists {
			return JobDescription{}, fmt.Errorf("%w: duplicate skill %q", ErrInvalidDetails, skill.Key)
		}

		keys[skill.Key] = struct{}{}
	}

	return d, nil
}

func (d JobDescription) validatePublication() error {
	switch {
	case utf8.RuneCountInString(d.Title) < 5:
		return fmt.Errorf("%w: title must contain at least 5 characters", ErrNotPublishable)
	case utf8.RuneCountInString(strings.TrimSpace(d.Description)) < 50:
		return fmt.Errorf("%w: description must contain at least 50 characters", ErrNotPublishable)
	case len(d.Skills) == 0:
		return fmt.Errorf("%w: at least one skill is required", ErrNotPublishable)
	default:
		return nil
	}
}

func (v *Vacancy) checkChange(now time.Time) error {
	switch {
	case v == nil || v.Version <= 0:
		return ErrInvalidVacancy
	case now.IsZero() || now.Before(v.UpdatedAt) || v.Version == math.MaxInt64:
		return fmt.Errorf("%w: invalid change time or exhausted version", ErrInvalidVacancy)
	default:
		return nil
	}
}

func (v *Vacancy) touch(now time.Time) {
	v.Version++
	v.UpdatedAt = now.UTC()
}

func (v *Vacancy) transition(from, to Status, now time.Time) error {
	if err := v.checkChange(now); err != nil {
		return err
	}

	if v.Status != from {
		return fmt.Errorf("%w: cannot change %s to %s", ErrInvalidTransition, v.Status, to)
	}

	switch to {
	case StatusPublished:
		if err := v.JobDescription.validatePublication(); err != nil {
			return err
		}
		if from == StatusDraft {
			v.FirstPublishedAt = now.UTC()
		}
		v.PublishedAt = now.UTC()
	case StatusClosed:
		v.ClosedAt = now.UTC()
	}

	v.Status = to
	v.touch(now)
	return nil
}
