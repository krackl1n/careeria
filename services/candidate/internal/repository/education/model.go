package education

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID           uuid.UUID
	CandidateID  uuid.UUID
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Institution  string
	Program      string
	Degree       string
	FieldOfStudy string
	StartedOn    pgtype.Date
	EndedOn      pgtype.Date
}
