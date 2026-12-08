package preferences

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type Relocation int

const (
	RelocationUnspecified Relocation = iota
	RelocationAllowed
	RelocationNotAllowed
)

var relocationValues = map[Relocation]struct{}{
	RelocationUnspecified: {},
	RelocationAllowed:     {},
	RelocationNotAllowed:  {},
}

func (r Relocation) Validate() error {
	if _, ok := relocationValues[r]; !ok {
		return fmt.Errorf("%w: unknown relocation preference %d", domain.ErrInvalid, r)
	}
	return nil
}
