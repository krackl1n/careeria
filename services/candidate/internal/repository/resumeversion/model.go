package resumeversion

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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
