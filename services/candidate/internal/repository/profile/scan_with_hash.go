package profile

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanWithHash(source pgx.Row, hash *string) (row, error) {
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
		hash,
	)
	return m, pgutil.Error("scan profile request", err)
}
