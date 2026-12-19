package candidateview

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type cardRow struct {
	IdentityID         uuid.UUID
	CandidateID        uuid.UUID
	CreatedAt          time.Time
	DisplayName        string
	Headline           string
	About              string
	Location           string
	Timezone           string
	SearchStatus       string
	DesiredRoles       []string
	SeniorityLevels    []string
	EmploymentTypes    []string
	WorkFormats        []string
	PreferredLocations []string
	WillingToRelocate  *bool
	Minimum            pgtype.Int8
	Maximum            pgtype.Int8
	Currency           string
	Period             string
}

func scanCard(source pgx.Row) (cardRow, error) {
	var m cardRow
	err := source.Scan(
		&m.CandidateID, &m.IdentityID,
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
	return m, repository.Errors.Translate("read candidate card", err)
}
