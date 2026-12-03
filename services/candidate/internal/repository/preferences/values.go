package preferences

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func values(s domain.Preferences) ([]any, error) {
	return []any{s.CandidateID, pgutil.Strings(s.CareerPlan.DesiredRoles), pgutil.Strings(s.CareerPlan.SeniorityLevels), pgutil.Strings(s.CareerPlan.EmploymentTypes), pgutil.Strings(s.CareerPlan.WorkFormats), pgutil.Strings(s.CareerPlan.PreferredLocations), s.CareerPlan.WillingToRelocate, s.CareerPlan.Compensation.Minimum, s.CareerPlan.Compensation.Maximum, s.CareerPlan.Compensation.Currency, s.CareerPlan.Compensation.Period, s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
