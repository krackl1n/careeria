package score

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

type Percentage uint32

const Full Percentage = 10000

func (p Percentage) Validate() error {
	if p > Full {
		return fmt.Errorf("%w: percentage must be between 0 and 10000 basis points", domain.ErrInvalid)
	}
	return nil
}
