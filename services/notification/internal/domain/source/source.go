package source

import (
	"time"

	"github.com/google/uuid"
)

type Receipt struct {
	Consumer    string
	EventID     uuid.UUID
	Hash        string
	Outcome     string
	ProcessedAt time.Time
}
