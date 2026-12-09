package preferences

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type WorkFormat string

const (
	WorkOffice WorkFormat = "OFFICE"
	WorkRemote WorkFormat = "REMOTE"
	WorkHybrid WorkFormat = "HYBRID"
)

var validWorkFormat = map[WorkFormat]struct{}{
	WorkOffice: {},
	WorkRemote: {},
	WorkHybrid: {},
}

func (v WorkFormat) Validate() error {
	if _, ok := validWorkFormat[v]; !ok {
		return fmt.Errorf("%w: unknown WorkFormat %q", domain.ErrInvalid, v)
	}
	return nil
}
