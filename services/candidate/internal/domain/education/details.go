package education

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Details struct {
	Institution, Program, Degree, FieldOfStudy string
	StartedOn, EndedOn                         *value.Date
}

func (d Details) Validate() error {
	if !value.Text(d.Institution, 300) || len([]rune(d.Program)) > 300 || len([]rune(d.Degree)) > 200 || len([]rune(d.FieldOfStudy)) > 300 || value.Dates(d.StartedOn, d.EndedOn) != nil {
		return domain.ErrInvalid
	}
	return nil
}
func cloneDetails(d Details) Details {
	d.StartedOn = value.Clone(d.StartedOn)
	d.EndedOn = value.Clone(d.EndedOn)
	return d
}
