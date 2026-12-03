package resumepreference

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	CandidateID     uuid.UUID
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	PrimaryResumeID pgtype.UUID
}
