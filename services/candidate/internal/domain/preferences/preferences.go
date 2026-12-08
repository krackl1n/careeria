package preferences

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	MaxLabelLength = 200
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

type Compensation struct {
	Minimum  Amount
	Maximum  Amount
	Currency string
	Period   SalaryPeriod
}

type CareerPlan struct {
	DesiredRoles       []string
	SeniorityLevels    []SeniorityLevel
	EmploymentTypes    []EmploymentType
	WorkFormats        []WorkFormat
	PreferredLocations []string
	Relocation         Relocation
	Compensation       Compensation
}

type Preferences struct {
	CandidateID uuid.UUID
	CareerPlan  CareerPlan
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func New(candidateID uuid.UUID, now time.Time) (*Preferences, error) {
	if value.IDs(candidateID) != nil || now.IsZero() {
		return nil, fmt.Errorf("%w: preferences requires valid identifiers and creation data", domain.ErrInvalid)
	}

	return &Preferences{
		CandidateID: candidateID,
		Version:     1,
		CreatedAt:   now.UTC(),
		UpdatedAt:   now.UTC(),
	}, nil
}

func (a *Preferences) SetCareerGoals(roles []string, seniority []SeniorityLevel, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}
	if err := validateLabels(roles); err != nil {
		return fmt.Errorf("desired roles: %w", err)
	}
	if err := validateChoices(seniority); err != nil {
		return fmt.Errorf("seniority levels: %w", err)
	}
	a.CareerPlan.DesiredRoles = slices.Clone(roles)
	a.CareerPlan.SeniorityLevels = slices.Clone(seniority)
	a.advance(now)
	return nil
}

func (a *Preferences) SetWorkingConditions(employment []EmploymentType, formats []WorkFormat, locations []string, relocate Relocation, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}
	if err := validateChoices(employment); err != nil {
		return fmt.Errorf("employment types: %w", err)
	}
	if err := validateChoices(formats); err != nil {
		return fmt.Errorf("work formats: %w", err)
	}
	if err := validateLabels(locations); err != nil {
		return fmt.Errorf("preferred locations: %w", err)
	}
	if err := relocate.Validate(); err != nil {
		return err
	}
	a.CareerPlan.EmploymentTypes = slices.Clone(employment)
	a.CareerPlan.WorkFormats = slices.Clone(formats)
	a.CareerPlan.PreferredLocations = slices.Clone(locations)
	a.CareerPlan.Relocation = relocate
	a.advance(now)
	return nil
}

func (a *Preferences) SetCompensation(compensation Compensation, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}
	if err := compensation.Validate(); err != nil {
		return err
	}
	a.CareerPlan.Compensation = compensation
	a.advance(now)
	return nil
}

func (a *Preferences) ReviseCareerPlan(details CareerPlan, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if err := details.Validate(); err != nil {
		return err
	}

	details.DesiredRoles = slices.Clone(details.DesiredRoles)
	details.PreferredLocations = slices.Clone(details.PreferredLocations)
	details.SeniorityLevels = slices.Clone(details.SeniorityLevels)
	details.EmploymentTypes = slices.Clone(details.EmploymentTypes)
	details.WorkFormats = slices.Clone(details.WorkFormats)
	a.CareerPlan = details
	a.advance(now)
	return nil
}

func (c Compensation) Validate() error {
	for _, amount := range []Amount{
		c.Minimum,
		c.Maximum,
	} {
		if err := amount.Validate(); err != nil {
			return err
		}
	}

	if c.Minimum.Specified && c.Maximum.Specified && c.Minimum.MinorUnits > c.Maximum.MinorUnits {
		return fmt.Errorf("%w: minimum compensation exceeds maximum", domain.ErrInvalid)
	}

	if c.Currency != "" && !currencyCode.MatchString(c.Currency) {
		return fmt.Errorf("%w: currency must be an uppercase three-letter code", domain.ErrInvalid)
	}

	if c.Period != "" {
		if err := c.Period.Validate(); err != nil {
			return err
		}
	}

	if c.Minimum.Specified || c.Maximum.Specified {
		if c.Currency == "" || c.Period == "" {
			return fmt.Errorf("%w: compensation amount requires currency and period", domain.ErrInvalid)
		}
	}

	return nil
}

func (d CareerPlan) Validate() error {
	if err := d.Relocation.Validate(); err != nil {
		return err
	}
	if err := validateLabels(d.DesiredRoles); err != nil {
		return fmt.Errorf("desired roles: %w", err)
	}
	if err := validateLabels(d.PreferredLocations); err != nil {
		return fmt.Errorf("preferred locations: %w", err)
	}
	if err := validateChoices(d.SeniorityLevels); err != nil {
		return fmt.Errorf("seniority levels: %w", err)
	}
	if err := validateChoices(d.EmploymentTypes); err != nil {
		return fmt.Errorf("employment types: %w", err)
	}
	if err := validateChoices(d.WorkFormats); err != nil {
		return fmt.Errorf("work formats: %w", err)
	}
	return d.Compensation.Validate()
}

func validateLabels(items []string) error {
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		key := strings.ToLower(strings.TrimSpace(item))
		if !value.Text(item, MaxLabelLength) {
			return fmt.Errorf("%w: invalid label %q", domain.ErrInvalid, item)
		}
		if seen[key] {
			return fmt.Errorf("%w: duplicate label %q", domain.ErrInvalid, item)
		}
		seen[key] = true
	}
	return nil
}

func validateChoices[T interface {
	comparable
	Validate() error
}](items []T) error {
	seen := make(map[T]bool, len(items))
	for _, item := range items {
		if err := item.Validate(); err != nil {
			return err
		}
		if seen[item] {
			return fmt.Errorf("%w: duplicate choice %v", domain.ErrInvalid, item)
		}
		seen[item] = true
	}
	return nil
}

func (a *Preferences) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Preferences) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Preferences) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: preferences version changed", domain.ErrConflict)
	}
	return nil
}
