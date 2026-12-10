package companyview

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                 uuid.UUID
	Name               string
	LegalName          pgtype.Text
	Country            pgtype.Text
	Number             pgtype.Text
	Description        pgtype.Text
	WebsiteURL         pgtype.Text
	Lifecycle          string
	BlockedAt          pgtype.Timestamptz
	BlockedBy          pgtype.UUID
	BlockReason        pgtype.Text
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	VerificationID     pgtype.UUID
	VerificationStatus pgtype.Text
	DecidedAt          pgtype.Timestamptz
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.Name,
		&m.LegalName,
		&m.Country,
		&m.Number,
		&m.Description,
		&m.WebsiteURL,
		&m.Lifecycle,
		&m.BlockedAt,
		&m.BlockedBy,
		&m.BlockReason,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.VerificationID,
		&m.VerificationStatus,
		&m.DecidedAt,
	)
	return m, err
}
