package preferences

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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
