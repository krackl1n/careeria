package preferences

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	MaxLabelLength        = 200
	MaxAmount      Amount = 999_999_999_999_999_999
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

const (
	SeniorityIntern      = "INTERN"
	SeniorityJunior      = "JUNIOR"
	SeniorityMiddle      = "MIDDLE"
	SenioritySenior      = "SENIOR"
	SeniorityLead        = "LEAD"
	EmploymentFullTime   = "FULL_TIME"
	EmploymentPartTime   = "PART_TIME"
	EmploymentContract   = "CONTRACT"
	EmploymentInternship = "INTERNSHIP"
	WorkOffice           = "OFFICE"
	WorkRemote           = "REMOTE"
	WorkHybrid           = "HYBRID"
	SalaryPerHour        = "HOUR"
	SalaryPerMonth       = "MONTH"
	SalaryPerYear        = "YEAR"
)

var seniorityLevels = []string{SeniorityIntern, SeniorityJunior, SeniorityMiddle, SenioritySenior, SeniorityLead}
var employmentTypes = []string{EmploymentFullTime, EmploymentPartTime, EmploymentContract, EmploymentInternship}
var workFormats = []string{WorkOffice, WorkRemote, WorkHybrid}

type Amount int64
type Compensation struct {
	Minimum  *Amount
	Maximum  *Amount
	Currency string
	Period   string
}

type CareerPlan struct {
	DesiredRoles       []string
	SeniorityLevels    []string
	EmploymentTypes    []string
	WorkFormats        []string
	PreferredLocations []string
	WillingToRelocate  *bool
	Compensation       Compensation
}

type Preferences struct {
	CandidateID uuid.UUID
	CareerPlan  CareerPlan
	value.Revision
}

func New(candidateID uuid.UUID, now time.Time) (*Preferences, error) {
	if value.IDs(candidateID) != nil || now.IsZero() {
		return nil, domain.ErrInvalid
	}

	return &Preferences{
		CandidateID: candidateID,
		Revision:    value.NewRevision(now),
	}, nil
}

func (a *Preferences) SetCareerGoals(roles, seniority []string, now time.Time) error {
	p := a.CareerPlan
	p.DesiredRoles = roles
	p.SeniorityLevels = seniority
	return a.ReviseCareerPlan(p, now)
}

func (a *Preferences) SetWorkingConditions(employment, formats, locations []string, relocate *bool, now time.Time) error {
	p := a.CareerPlan
	p.EmploymentTypes = employment
	p.WorkFormats = formats
	p.PreferredLocations = locations
	p.WillingToRelocate = relocate
	return a.ReviseCareerPlan(p, now)
}

func (a *Preferences) SetCompensation(compensation Compensation, now time.Time) error {
	p := a.CareerPlan
	p.Compensation = compensation
	return a.ReviseCareerPlan(p, now)
}

func (a *Preferences) ReviseCareerPlan(details CareerPlan, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	d, err := details.normalized()
	if err != nil {
		return err
	}

	a.CareerPlan = d
	a.Advance(now)
	return nil
}

func (c Compensation) Validate() error {
	for _, amount := range []*Amount{c.Minimum, c.Maximum} {
		if amount != nil && (*amount < 0 || *amount > MaxAmount) {
			return domain.ErrInvalid
		}
	}

	if c.Minimum != nil && c.Maximum != nil && *c.Minimum > *c.Maximum {
		return domain.ErrInvalid
	}

	if c.Currency != "" && !currencyCode.MatchString(c.Currency) {
		return domain.ErrInvalid
	}

	switch c.Period {
	case "", SalaryPerHour, SalaryPerMonth, SalaryPerYear:
	default:
		return domain.ErrInvalid
	}

	if c.Minimum != nil || c.Maximum != nil {
		if c.Currency == "" || c.Period == "" {
			return domain.ErrInvalid
		}
	}

	return nil
}

func (d CareerPlan) normalized() (CareerPlan, error) {
	var err error
	d.DesiredRoles, err = normalizeChoices(d.DesiredRoles, nil)
	if err != nil {
		return CareerPlan{}, err
	}

	d.SeniorityLevels, err = normalizeChoices(d.SeniorityLevels, seniorityLevels)
	if err != nil {
		return CareerPlan{}, err
	}

	d.EmploymentTypes, err = normalizeChoices(d.EmploymentTypes, employmentTypes)
	if err != nil {
		return CareerPlan{}, err
	}

	d.WorkFormats, err = normalizeChoices(d.WorkFormats, workFormats)
	if err != nil {
		return CareerPlan{}, err
	}

	d.PreferredLocations, err = normalizeChoices(d.PreferredLocations, nil)
	if err != nil {
		return CareerPlan{}, err
	}

	if err := d.Compensation.Validate(); err != nil {
		return CareerPlan{}, err
	}

	d.WillingToRelocate = value.Clone(d.WillingToRelocate)
	d.Compensation.Minimum = value.Clone(d.Compensation.Minimum)
	d.Compensation.Maximum = value.Clone(d.Compensation.Maximum)
	return d, nil
}

func normalizeChoices(input, allowed []string) ([]string, error) {
	result := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, item := range input {
		item = strings.TrimSpace(item)
		if !value.Text(item, MaxLabelLength) {
			return nil, domain.ErrInvalid
		}

		key := strings.ToLower(item)
		if seen[key] {
			return nil, domain.ErrInvalid
		}

		if len(allowed) > 0 && !slices.Contains(allowed, item) {
			return nil, domain.ErrInvalid
		}

		seen[key] = true
		result = append(result, item)
	}

	return result, nil
}

type Config struct{ MaxItems int }

func (c Config) Validate() error {
	if c.MaxItems < 1 {
		return domain.ErrInvalid
	}

	return nil
}
