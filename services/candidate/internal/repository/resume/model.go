package resume

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID              uuid.UUID
	CandidateID     uuid.UUID
	Version         int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Title           string
	Language        string
	Lifecycle       string
	ActiveVersionID pgtype.UUID
}
