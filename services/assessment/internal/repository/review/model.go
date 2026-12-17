package review

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
)

type row struct {
	ID                 uuid.UUID
	SessionID          uuid.UUID
	ReviewerIdentityID uuid.UUID
	Feedback           string
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Keys               []string
	Scores             []uint32
}

func scan(source pgx.Row) (row, error) {
	var m row
	err := source.Scan(
		&m.ID,
		&m.SessionID,
		&m.ReviewerIdentityID,
		&m.Feedback,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.Keys,
		&m.Scores,
	)

	return m, err
}
