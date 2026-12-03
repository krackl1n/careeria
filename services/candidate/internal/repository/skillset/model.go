package skillset

import (
	"time"

	"github.com/google/uuid"
)

type row struct {
	CandidateID  uuid.UUID
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Keys         []string
	DisplayNames []string
	Levels       []string
}
