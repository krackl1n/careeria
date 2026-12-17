package policy

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Catalog map[string]Content

func (c Catalog) ForPurpose(purpose string) (Content, error) {
	p, ok := c[purpose]
	if !ok {
		return Content{}, fmt.Errorf("%w: purpose %q is not configured", domain.ErrInvalid, purpose)
	}
	if err := p.Validate(); err != nil {
		return Content{}, fmt.Errorf("purpose %q: %w", purpose, err)
	}
	return p, nil
}

func (c Catalog) Validate() error {
	for purpose, p := range c {
		if purpose == "" {
			return fmt.Errorf("%w: empty purpose key", domain.ErrInvalid)
		}
		if err := p.Validate(); err != nil {
			return fmt.Errorf("purpose %q: %w", purpose, err)
		}
	}
	return nil
}
