package check

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Outcome struct {
	Status Status
	Code   string
}

func (o Outcome) Validate() error {
	if o.Status != Passed && o.Status != Failed && o.Status != Error {
		return fmt.Errorf("%w: scanner returned an incomplete outcome", domain.ErrInvalid)
	}
	if o.Status != Passed || o.Code != "" {
		return ValidateSafeCode(o.Code)
	}
	return nil
}
