package preferences

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

const MaxAmount int64 = 999_999_999_999_999_999

type Amount struct {
	MinorUnits int64
	Specified  bool
}

func (a Amount) Validate() error {
	if !a.Specified && a.MinorUnits != 0 {
		return fmt.Errorf("%w: unspecified compensation amount must be empty", domain.ErrInvalid)
	}
	if a.Specified && (a.MinorUnits < 0 || a.MinorUnits > MaxAmount) {
		return fmt.Errorf("%w: compensation amount outside supported range", domain.ErrInvalid)
	}
	return nil
}
