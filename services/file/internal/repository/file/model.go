package file

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID               uuid.UUID
	OwnerIdentityID  uuid.UUID
	Purpose          string
	State            string
	DeclaredFilename string
	DeclaredMIME     pgtype.Text
	DeclaredSize     pgtype.Int8
	DeclaredChecksum pgtype.Text
	VerifiedMIME     pgtype.Text
	VerifiedSize     pgtype.Int8
	VerifiedChecksum pgtype.Text
	StorageObjectKey string
	StorageVersionID pgtype.Text
	RejectionCode    pgtype.Text
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ReadyAt          pgtype.Timestamptz
	DeletedAt        pgtype.Timestamptz
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.OwnerIdentityID,
		&m.Purpose,
		&m.State,
		&m.DeclaredFilename,
		&m.DeclaredMIME,
		&m.DeclaredSize,
		&m.DeclaredChecksum,
		&m.VerifiedMIME,
		&m.VerifiedSize,
		&m.VerifiedChecksum,
		&m.StorageObjectKey,
		&m.StorageVersionID,
		&m.RejectionCode,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.ReadyAt,
		&m.DeletedAt,
	)
	return m, err
}
