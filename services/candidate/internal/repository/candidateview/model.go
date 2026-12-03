package candidateview

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type cardRow struct {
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
