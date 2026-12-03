package profile

import (
	pgx "github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func scanWithHash(source pgx.Row, hash *string) (row, error) {
	var m row
	err := source.Scan(&m.State.ID, &m.State.IdentityID, &m.State.Details.DisplayName, &m.State.Details.Headline, &m.State.Details.About, &m.State.Details.Location, &m.State.Details.Timezone, &m.State.Lifecycle, &m.State.SearchStatus, &m.State.Visibility, &m.State.ContactVisibility, &m.State.Version, &m.State.CreatedAt, &m.State.UpdatedAt, &m.Collection, hash)
	return m, pgutil.Error("scan profile request", err)
}
