package profile

import (
	"time"

	"github.com/google/uuid"
)

type row struct {
	ID                uuid.UUID
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
	IdentityID        uuid.UUID
	DisplayName       string
	Headline          string
	About             string
	Location          string
	Timezone          string
	Lifecycle         string
	SearchStatus      string
	Visibility        string
	ContactVisibility string
	LinkLabels        []string
	LinkURLs          []string
}
