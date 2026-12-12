package uploadsession

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                     uuid.UUID
	FileID                 uuid.UUID
	InitialBindingID       uuid.UUID
	CallerService          string
	BeginOperationID       uuid.UUID
	RequestHash            string
	State                  string
	MultipartUploadID      pgtype.Text
	ExpiresAt              time.Time
	LastUploadURLExpiresAt pgtype.Timestamptz
	Version                int64
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.FileID,
		&m.InitialBindingID,
		&m.CallerService,
		&m.BeginOperationID,
		&m.RequestHash,
		&m.State,
		&m.MultipartUploadID,
		&m.ExpiresAt,
		&m.LastUploadURLExpiresAt,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, err
}
