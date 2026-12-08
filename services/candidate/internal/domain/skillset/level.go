package skillset

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type Level string

const (
	Unspecified  Level = ""
	Beginner     Level = "BEGINNER"
	Intermediate Level = "INTERMEDIATE"
	Advanced     Level = "ADVANCED"
	Expert       Level = "EXPERT"
)

var levels = map[Level]struct{}{
	Unspecified:  {},
	Beginner:     {},
	Intermediate: {},
	Advanced:     {},
	Expert:       {},
}

func (v Level) Validate() error {
	if _, ok := levels[v]; !ok {
		return fmt.Errorf("%w: unknown skill level %q", domain.ErrInvalid, v)
	}
	return nil
}
