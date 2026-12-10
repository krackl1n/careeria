package registration

import (
	"fmt"
	"strings"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

type Details struct {
	LegalName string
	Country   string
	Number    string
}

func (r Details) Validate() error {
	if r.LegalName != "" && strings.TrimSpace(r.LegalName) == "" {
		return fmt.Errorf("%w: legal name cannot consist of whitespace", domain.ErrInvalid)
	}

	if r.Number != "" && strings.TrimSpace(r.Number) == "" {
		return fmt.Errorf("%w: registration number cannot consist of whitespace", domain.ErrInvalid)
	}

	if r.Country != "" {
		if len(r.Country) != 2 || r.Country[0] < 'A' || r.Country[0] > 'Z' || r.Country[1] < 'A' || r.Country[1] > 'Z' {
			return fmt.Errorf("%w: registration country must contain two uppercase letters", domain.ErrInvalid)
		}
	}

	return nil
}

func (r Details) RequireComplete() error {
	if err := r.Validate(); err != nil {
		return err
	}

	if strings.TrimSpace(r.LegalName) == "" || r.Country == "" || strings.TrimSpace(r.Number) == "" {
		return fmt.Errorf("%w: verification requires legal name, country and registration number", domain.ErrInvalid)
	}

	return nil
}
