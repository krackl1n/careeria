package preferences

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type EmploymentType string

const (
	EmploymentFullTime   EmploymentType = "FULL_TIME"
	EmploymentPartTime   EmploymentType = "PART_TIME"
	EmploymentContract   EmploymentType = "CONTRACT"
	EmploymentInternship EmploymentType = "INTERNSHIP"
)

var validEmploymentType = map[EmploymentType]struct{}{
	EmploymentFullTime:   {},
	EmploymentPartTime:   {},
	EmploymentContract:   {},
	EmploymentInternship: {},
}

func (v EmploymentType) Validate() error {
	if _, ok := validEmploymentType[v]; !ok {
		return fmt.Errorf("%w: unknown EmploymentType %q", domain.ErrInvalid, v)
	}
	return nil
}
