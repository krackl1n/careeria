package grading

import (
	"fmt"
	"regexp"
	"strings"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

var criterionKey = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type Criterion struct {
	Key    string
	Title  string
	Weight score.Percentage
}

func (c Criterion) Validate() error {
	if !criterionKey.MatchString(c.Key) || strings.TrimSpace(c.Title) == "" || c.Weight == 0 {
		return fmt.Errorf("%w: criterion needs a key, title and positive weight", domain.ErrInvalid)
	}
	if err := c.Weight.Validate(); err != nil {
		return fmt.Errorf("criterion %s: %w", c.Key, err)
	}
	return nil
}
