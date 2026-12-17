package readmodel

import (
	"time"

	"github.com/google/uuid"
)

type TimeCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}
