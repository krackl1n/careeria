package profile

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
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

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.IdentityID,
		&m.DisplayName,
		&m.Headline,
		&m.About,
		&m.Location,
		&m.Timezone,
		&m.Lifecycle,
		&m.SearchStatus,
		&m.Visibility,
		&m.ContactVisibility,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.LinkLabels,
		&m.LinkURLs,
	)
	return m, repository.Errors.Translate("scan profile", err)
}
