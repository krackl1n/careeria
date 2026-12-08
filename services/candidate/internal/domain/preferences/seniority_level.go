package preferences

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type SeniorityLevel string

const (
	SeniorityIntern SeniorityLevel = "INTERN"
	SeniorityJunior SeniorityLevel = "JUNIOR"
	SeniorityMiddle SeniorityLevel = "MIDDLE"
	SenioritySenior SeniorityLevel = "SENIOR"
	SeniorityLead   SeniorityLevel = "LEAD"
)

var validSeniorityLevel = map[SeniorityLevel]struct{}{
	SeniorityIntern: {},
	SeniorityJunior: {},
	SeniorityMiddle: {},
	SenioritySenior: {},
	SeniorityLead:   {},
}

func (v SeniorityLevel) Validate() error {
	if _, ok := validSeniorityLevel[v]; !ok {
		return fmt.Errorf("%w: unknown SeniorityLevel %q", domain.ErrInvalid, v)
	}
	return nil
}
