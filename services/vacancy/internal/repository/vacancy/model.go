package vacancy

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type row struct {
	ID                 uuid.UUID
	CompanyID          uuid.UUID
	AuthorID           uuid.UUID
	Title              string
	Description        string
	WorkFormat         string
	Location           pgtype.Text
	RequiredExperience pgtype.Text
	EmploymentType     pgtype.Text
	Status             string
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	FirstPublishedAt   pgtype.Timestamptz
	PublishedAt        pgtype.Timestamptz
	ClosedAt           pgtype.Timestamptz
	Minimum            pgtype.Int8
	Maximum            pgtype.Int8
	Currency           pgtype.Text
	Period             pgtype.Text
	TaxBasis           pgtype.Text
	Bonus              pgtype.Text
	SkillKeys          []string
	SkillNames         []string
}
