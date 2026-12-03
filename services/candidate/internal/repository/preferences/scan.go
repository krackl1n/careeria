package preferences

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(&m.State.CandidateID, &m.State.Details.DesiredRoles, &m.State.Details.SeniorityLevels, &m.State.Details.EmploymentTypes, &m.State.Details.WorkFormats, &m.State.Details.PreferredLocations, &m.State.Details.WillingToRelocate, &m.Minimum, &m.Maximum, &m.State.Details.Compensation.Currency, &m.State.Details.Compensation.Period, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt)
	return m, pgutil.Error("scan preferences", err)
}
