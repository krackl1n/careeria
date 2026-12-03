package candidateview

import (
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanCard(source pgx.Row) (cardRow, error) {
	var m cardRow
	err := source.Scan(
		&m.CandidateID,
		&m.CreatedAt,
		&m.DisplayName,
		&m.Headline,
		&m.About,
		&m.Location,
		&m.Timezone,
		&m.SearchStatus,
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
	)
	return m, pgutil.Error("read candidate card", err)
}
