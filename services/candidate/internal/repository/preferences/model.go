package preferences

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type row struct {
	CandidateID        uuid.UUID
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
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
	return m, repository.Errors.Translate("scan preferences", err)
}
