package preferences

import (
	"regexp"
	"strings"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const MaxItems = 20

// Amount is an exact nonnegative number of hundredths (NUMERIC(18,2)).
type Amount int64
type Compensation struct {
	Minimum, Maximum *Amount
	Currency, Period string
}
type Details struct {
	DesiredRoles, SeniorityLevels, EmploymentTypes, WorkFormats, PreferredLocations []string
	WillingToRelocate                                                               *bool
	Compensation                                                                    Compensation
}

func (d Details) clone() Details {
	d.DesiredRoles = append([]string(nil), d.DesiredRoles...)
	d.SeniorityLevels = append([]string(nil), d.SeniorityLevels...)
	d.EmploymentTypes = append([]string(nil), d.EmploymentTypes...)
	d.WorkFormats = append([]string(nil), d.WorkFormats...)
	d.PreferredLocations = append([]string(nil), d.PreferredLocations...)
	d.WillingToRelocate = value.Clone(d.WillingToRelocate)
	d.Compensation.Minimum = value.Clone(d.Compensation.Minimum)
	d.Compensation.Maximum = value.Clone(d.Compensation.Maximum)
	return d
}
func (d Details) normalized() (Details, error) {
	d = d.clone()
	for _, items := range [][]string{d.DesiredRoles, d.SeniorityLevels, d.EmploymentTypes, d.WorkFormats, d.PreferredLocations} {
		if len(items) > MaxItems {
			return Details{}, domain.ErrInvalid
		}
		seen := map[string]bool{}
		for i := range items {
			items[i] = strings.TrimSpace(items[i])
			key := strings.ToLower(items[i])
			if !value.Text(items[i], 200) || seen[key] {
				return Details{}, domain.ErrInvalid
			}
			seen[key] = true
		}
	}
	for _, v := range d.SeniorityLevels {
		switch v {
		case "INTERN", "JUNIOR", "MIDDLE", "SENIOR", "LEAD":
		default:
			return Details{}, domain.ErrInvalid
		}
	}
	for _, v := range d.EmploymentTypes {
		switch v {
		case "FULL_TIME", "PART_TIME", "CONTRACT", "INTERNSHIP":
		default:
			return Details{}, domain.ErrInvalid
		}
	}
	for _, v := range d.WorkFormats {
		switch v {
		case "OFFICE", "REMOTE", "HYBRID":
		default:
			return Details{}, domain.ErrInvalid
		}
	}
	c := d.Compensation
	for _, p := range []*Amount{c.Minimum, c.Maximum} {
		if p != nil && (*p < 0 || *p > 999999999999999999) {
			return Details{}, domain.ErrInvalid
		}
	}
	if c.Minimum != nil && c.Maximum != nil && *c.Minimum > *c.Maximum {
		return Details{}, domain.ErrInvalid
	}
	if c.Currency != "" && !regexp.MustCompile(`^[A-Z]{3}$`).MatchString(c.Currency) {
		return Details{}, domain.ErrInvalid
	}
	if c.Period != "" && c.Period != "HOUR" && c.Period != "MONTH" && c.Period != "YEAR" {
		return Details{}, domain.ErrInvalid
	}
	if (c.Minimum != nil || c.Maximum != nil) && (c.Currency == "" || c.Period == "") {
		return Details{}, domain.ErrInvalid
	}
	return d, nil
}
