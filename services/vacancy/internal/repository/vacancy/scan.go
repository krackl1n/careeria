package vacancy

import (
	"errors"

	"github.com/jackc/pgx/v5"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func scan(source pgx.Row, extra ...any) (row, error) {
	var m row
	targets := []any{
		&m.ID,
		&m.CompanyID,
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
	targets = append(targets, extra...)
	if err := source.Scan(targets...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return row{}, domain.ErrNotFound
		}

		return row{}, err
	}

	return m, nil
}
