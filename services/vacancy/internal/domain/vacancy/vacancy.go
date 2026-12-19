package vacancy

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
)

var (
	ErrIdempotencyConflict      = apperr.New(apperr.TypeAlreadyExists, "vacancy_operation_reused", "idempotency key reused with different input", nil)
	ErrPermissionDenied         = apperr.New(apperr.TypeForbidden, "vacancy_access_denied", "vacancy access denied", nil)
	ErrUnauthenticated          = apperr.New(apperr.TypeUnauthorized, "vacancy_actor_required", "authenticated principal is required", nil)
	ErrAuthorizationUnavailable = apperr.New(apperr.TypeUnavailable, "vacancy_authorization_unavailable", "authorization service unavailable", nil)
)

const maxAmount Amount = 999_999_999_999_999_999

var currencyCode = regexp.MustCompile("^[A-Z]{3}$")

var (
	ErrNotFound          = apperr.New(apperr.TypeNotFound, "vacancy_not_found", "vacancy not found", nil)
	ErrConflict          = apperr.New(apperr.TypeAlreadyExists, "vacancy_already_exists", "vacancy conflict", nil)
	ErrInvalidVacancy    = apperr.New(apperr.TypeInvalidArgument, "vacancy_invalid_input", "invalid vacancy", nil)
	ErrInvalidDetails    = apperr.New(apperr.TypeInvalidArgument, "vacancy_invalid_details", "invalid vacancy details", nil)
	ErrNotPublishable    = apperr.New(apperr.TypeConflict, "vacancy_not_publishable", "vacancy is not ready for publication", nil)
	ErrInvalidTransition = apperr.New(apperr.TypeConflict, "vacancy_invalid_transition", "operation is not allowed in the current vacancy status", nil)
	ErrVersionConflict   = apperr.New(apperr.TypeAborted, "vacancy_version_conflict", "vacancy version conflict", nil)
)

type Amount int64

type Compensation struct {
	Minimum  *Amount
	Maximum  *Amount
	Currency string
	Period   string
	TaxBasis TaxBasis
	Bonus    *string
}

type SkillRequirement struct {
	Key         string
	DisplayName string
}

type JobDescription struct {
	Seniority          string `json:",omitempty"`
	Specialization     string `json:",omitempty"`
	Title              string
	Description        string
	WorkFormat         WorkFormat
	Location           *string
	RequiredExperience *string
	EmploymentType     *string
	Compensation       *Compensation
	Skills             []SkillRequirement
}

type Vacancy struct {
	CompanyName      string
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

	for _, amount := range []*Amount{
		c.Minimum,
		c.Maximum,
	} {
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

	return c.TaxBasis.Validate()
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
	switch d.Seniority {
	case "", "SENIORITY_LEVEL_INTERN", "SENIORITY_LEVEL_JUNIOR", "SENIORITY_LEVEL_MIDDLE", "SENIORITY_LEVEL_SENIOR", "SENIORITY_LEVEL_LEAD":
	default:
		return JobDescription{}, fmt.Errorf("%w: unsupported seniority", ErrInvalidDetails)
	}
	switch d.Specialization {
	case "", "SOFTWARE_DEV", "ANALYTICS", "QA", "DESIGN_UX", "MANAGEMENT":
	default:
		return JobDescription{}, fmt.Errorf("%w: unsupported specialization", ErrInvalidDetails)
	}
	if d.Title == "" {
		return JobDescription{}, fmt.Errorf("%w: title is required", ErrInvalidDetails)
	}

	if err := d.WorkFormat.Validate(); err != nil {
		return JobDescription{}, err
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

func (v *Vacancy) ExpectVersion(expected int64) error {
	if expected < 1 || v.Version != expected {
		return fmt.Errorf("%w: vacancy version changed", ErrVersionConflict)
	}
	return nil
}

func (v *Vacancy) Creation(details JobDescription, stored, actual string) (*Vacancy, error) {
	if stored != actual {
		return nil, fmt.Errorf("%w: creation fingerprint differs", ErrIdempotencyConflict)
	}
	return NewDraft(v.ID, v.CompanyID, v.AuthorID, details, v.CreatedAt)
}

type DescriptionField string

const (
	TitleField              DescriptionField = "title"
	DescriptionTextField    DescriptionField = "description"
	WorkFormatField         DescriptionField = "work_format"
	LocationField           DescriptionField = "location"
	RequiredExperienceField DescriptionField = "required_experience"
	EmploymentTypeField     DescriptionField = "employment_type"
	CompensationField       DescriptionField = "compensation"
	SkillsField             DescriptionField = "skills"
)

func (v *Vacancy) ReviseFields(fields []DescriptionField, values JobDescription, now time.Time) error {
	if len(fields) == 0 {
		return fmt.Errorf("%w: description changes are empty", ErrInvalidDetails)
	}
	next := v.JobDescription
	for _, field := range fields {
		switch field {
		case TitleField:
			next.Title = values.Title
		case DescriptionTextField:
			next.Description = values.Description
		case WorkFormatField:
			next.WorkFormat = values.WorkFormat
		case LocationField:
			next.Location = values.Location
		case RequiredExperienceField:
			next.RequiredExperience = values.RequiredExperience
		case EmploymentTypeField:
			next.EmploymentType = values.EmploymentType
		case CompensationField:
			next.Compensation = values.Compensation
		case "seniority":
			next.Seniority = values.Seniority
		case "specialization":
			next.Specialization = values.Specialization
		case SkillsField:
			next.Skills = values.Skills
		default:
			return fmt.Errorf("%w: unsupported description field %q", ErrInvalidDetails, field)
		}
	}
	return v.ReviseDescription(next, now)
}
