package resumeversion

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

type row struct {
	ID               uuid.UUID
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ResumeID         uuid.UUID
	Ordinal          int32
	OperationID      uuid.UUID
	RequestHash      string
	FileID           pgtype.UUID
	Status           string
	OriginalFilename string
	MIME             pgtype.Text
	Size             pgtype.Int8
	Checksum         pgtype.Text
	ReadyAt          *time.Time
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.ResumeID,
		&m.Ordinal,
		&m.OperationID,
		&m.RequestHash,
		&m.FileID,
		&m.Status,
		&m.OriginalFilename,
		&m.MIME,
		&m.Size,
		&m.Checksum,
		&m.ReadyAt,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	return m, repository.Errors.Translate("scan resumeversion", err)
}
