package verification

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID             uuid.UUID
	CompanyID      uuid.UUID
	SubmittedBy    uuid.UUID
	Ordinal        int64
	Status         string
	LegalName      string
	Country        string
	Number         string
	SubmittedAt    time.Time
	DecidedBy      pgtype.UUID
	DecidedAt      pgtype.Timestamptz
	DecisionReason pgtype.Text
	Version        int64
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.CompanyID,
		&m.SubmittedBy,
		&m.Ordinal,
		&m.Status,
		&m.LegalName,
		&m.Country,
		&m.Number,
		&m.SubmittedAt,
		&m.DecidedBy,
		&m.DecidedAt,
		&m.DecisionReason,
		&m.Version,
	)
	return m, err
}
