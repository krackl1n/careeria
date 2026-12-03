package preferences

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.CandidateID,
		&m.DesiredRoles,
		&m.SeniorityLevels,
		&m.EmploymentTypes,
		&m.WorkFormats,
		&m.PreferredLocations,
		&m.WillingToRelocate,
		&m.Minimum,
		&m.Maximum,
		&m.Currency,
		&m.Period,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, pgutil.Error("scan preferences", err)
}
