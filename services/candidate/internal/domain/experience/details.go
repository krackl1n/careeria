package experience

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Details struct {
	CompanyName, Title, Description string
	CompanyID                       *uuid.UUID
	StartedOn                       value.Date
	EndedOn                         *value.Date
}

func (d Details) Validate() error {
	if !value.Text(d.CompanyName, 300) || !value.Text(d.Title, 300) || len([]rune(d.Description)) > 10000 || value.Dates(&d.StartedOn, d.EndedOn) != nil || (d.CompanyID != nil && *d.CompanyID == uuid.Nil) {
		return domain.ErrInvalid
	}
	return nil
}
func cloneDetails(d Details) Details {
	d.CompanyID = value.Clone(d.CompanyID)
	d.EndedOn = value.Clone(d.EndedOn)
	return d
}
