package binding

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                 uuid.UUID
	FileID             uuid.UUID
	OwnerService       string
	ResourceType       string
	ResourceID         uuid.UUID
	BindOperationID    uuid.UUID
	ReleaseOperationID pgtype.UUID
	Status             string
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	ReleasedAt         pgtype.Timestamptz
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.FileID,
		&m.OwnerService,
		&m.ResourceType,
		&m.ResourceID,
		&m.BindOperationID,
		&m.ReleaseOperationID,
		&m.Status,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.ReleasedAt,
	)
	return m, err
}
