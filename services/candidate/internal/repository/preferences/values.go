package preferences

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func values(s domain.State) ([]any, error) {
	return []any{s.CandidateID, pgutil.Strings(s.Details.DesiredRoles), pgutil.Strings(s.Details.SeniorityLevels), pgutil.Strings(s.Details.EmploymentTypes), pgutil.Strings(s.Details.WorkFormats), pgutil.Strings(s.Details.PreferredLocations), s.Details.WillingToRelocate, s.Details.Compensation.Minimum, s.Details.Compensation.Maximum, s.Details.Compensation.Currency, s.Details.Compensation.Period, s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
