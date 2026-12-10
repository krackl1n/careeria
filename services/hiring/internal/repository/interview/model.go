package interview

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID            uuid.UUID
	ApplicationID uuid.UUID
	InterviewType string
	Format        string
	Status        string
	Start         time.Time
	End           time.Time
	Room          pgtype.Text
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ParticipantID pgtype.UUID
	Role          pgtype.Text
	Score         pgtype.Int4
	Notes         pgtype.Text
	SubmittedAt   pgtype.Timestamptz
}

func scanRows(rows pgx.Rows) ([]row, error) {
	models := make([]row, 0)
	for rows.Next() {
		var m row
		err := rows.Scan(
			&m.ID,
			&m.ApplicationID,
			&m.InterviewType,
			&m.Format,
			&m.Status,
			&m.Start,
			&m.End,
			&m.Room,
			&m.Version,
			&m.CreatedAt,
			&m.UpdatedAt,
			&m.ParticipantID,
			&m.Role,
			&m.Score,
			&m.Notes,
			&m.SubmittedAt,
		)
		if err != nil {
			return nil, err
		}
		models = append(models, m)
	}
	return models, rows.Err()
}
