package conversation

import (
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID           uuid.UUID
	Type         string
	ContextID    pgtype.UUID
	Low          pgtype.UUID
	High         pgtype.UUID
	Status       string
	NextSequence int64
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type childRow struct {
	IdentityID          pgtype.UUID
	Role                pgtype.Text
	Status              pgtype.Text
	VisibleFromSequence pgtype.Int8
	JoinedAt            pgtype.Timestamptz
	RemovedAt           pgtype.Timestamptz
	ArchivedAt          pgtype.Timestamptz
	IsMuted             pgtype.Bool
}

func scan(source pgx.Row) (row, childRow, error) {
	var m row
	var c childRow
	err := source.Scan(
		&m.ID,
		&m.Type,
		&m.ContextID,
		&m.Low,
		&m.High,
		&m.Status,
		&m.NextSequence,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&c.IdentityID,
		&c.Role,
		&c.Status,
		&c.VisibleFromSequence,
		&c.JoinedAt,
		&c.RemovedAt,
		&c.ArchivedAt,
		&c.IsMuted,
	)
	return m, c, err
}
