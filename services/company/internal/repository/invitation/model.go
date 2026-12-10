package invitation

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                uuid.UUID
	CompanyID         uuid.UUID
	InviteeIdentityID uuid.UUID
	ProposedRole      string
	Status            string
	InvitedBy         uuid.UUID
	ExpiresAt         time.Time
	AcceptedAt        pgtype.Timestamptz
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CompanyID,
		&m.InviteeIdentityID,
		&m.ProposedRole,
		&m.Status,
		&m.InvitedBy,
		&m.ExpiresAt,
		&m.AcceptedAt,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, err
}
