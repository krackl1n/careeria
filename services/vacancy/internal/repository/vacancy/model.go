package vacancy

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

type row struct {
	Seniority, Specialization string
	CompanyName               string
	ID                        uuid.UUID
	CompanyID                 uuid.UUID
	AuthorID                  uuid.UUID
	Title                     string
	Description               string
	WorkFormat                string
	Location                  pgtype.Text
	RequiredExperience        pgtype.Text
	EmploymentType            pgtype.Text
	Status                    string
	Version                   int64
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	FirstPublishedAt          pgtype.Timestamptz
	PublishedAt               pgtype.Timestamptz
	ClosedAt                  pgtype.Timestamptz
	Minimum                   pgtype.Int8
	Maximum                   pgtype.Int8
	Currency                  pgtype.Text
	Period                    pgtype.Text
	TaxBasis                  pgtype.Text
	Bonus                     pgtype.Text
	SkillKeys                 []string
	SkillNames                []string
}

func scan(source pgx.Row) (row, error) {
	var m row
	targets := []any{
		&m.ID,
		&m.CompanyID, &m.CompanyName, &m.Seniority, &m.Specialization,
		&m.AuthorID,
		&m.Title,
		&m.Description,
		&m.WorkFormat,
		&m.Location,
		&m.RequiredExperience,
		&m.EmploymentType,
		&m.Status,
		&m.Version,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.FirstPublishedAt,
		&m.PublishedAt,
		&m.ClosedAt,
		&m.Minimum,
		&m.Maximum,
		&m.Currency,
		&m.Period,
		&m.TaxBasis,
		&m.Bonus,
		&m.SkillKeys,
		&m.SkillNames,
	}
	if err := source.Scan(targets...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return row{}, apperr.Wrap("vacancy.scan", domain.ErrNotFound)
		}

		return row{}, repository.Errors.Translate("scan vacancy", err)
	}

	return m, nil
}
