package preferences

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type SalaryPeriod string

const (
	SalaryPerHour  SalaryPeriod = "HOUR"
	SalaryPerMonth SalaryPeriod = "MONTH"
	SalaryPerYear  SalaryPeriod = "YEAR"
)

var validSalaryPeriod = map[SalaryPeriod]struct{}{
	SalaryPerHour:  {},
	SalaryPerMonth: {},
	SalaryPerYear:  {},
}

func (v SalaryPeriod) Validate() error {
	if _, ok := validSalaryPeriod[v]; !ok {
		return fmt.Errorf("%w: unknown SalaryPeriod %q", domain.ErrInvalid, v)
	}
	return nil
}
