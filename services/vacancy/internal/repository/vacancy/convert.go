package vacancy

import (
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func toDomain(m row) *domain.Vacancy {
	skills := make([]domain.SkillRequirement, len(m.SkillKeys))
	for i := range skills {
		skills[i] = domain.SkillRequirement{
			Key:         m.SkillKeys[i],
			DisplayName: m.SkillNames[i],
		}
	}

	var compensation *domain.Compensation
	if m.Minimum.Valid || m.Maximum.Valid || m.Currency.Valid || m.Period.Valid || m.TaxBasis.Valid || m.Bonus.Valid {
		compensation = &domain.Compensation{
			Currency: m.Currency.String,
			Period:   m.Period.String,
			TaxBasis: domain.TaxBasis(m.TaxBasis.String),
			Bonus:    nullableText(m.Bonus),
		}
		if m.Minimum.Valid {
			v := domain.Amount(m.Minimum.Int64)
			compensation.Minimum = &v
		}

		if m.Maximum.Valid {
			v := domain.Amount(m.Maximum.Int64)
			compensation.Maximum = &v
		}
	}

	return &domain.Vacancy{
		ID:        m.ID,
		CompanyID: m.CompanyID, CompanyName: m.CompanyName,
		AuthorID: m.AuthorID,
		JobDescription: domain.JobDescription{
			Seniority: m.Seniority, Specialization: m.Specialization,
			Title:              m.Title,
			Description:        m.Description,
			WorkFormat:         domain.WorkFormat(m.WorkFormat),
			Location:           nullableText(m.Location),
			RequiredExperience: nullableText(m.RequiredExperience),
			EmploymentType:     nullableText(m.EmploymentType),
			Compensation:       compensation,
			Skills:             skills,
		},
		Status:           domain.Status(m.Status),
		Version:          m.Version,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
		FirstPublishedAt: m.FirstPublishedAt.Time,
		PublishedAt:      m.PublishedAt.Time,
		ClosedAt:         m.ClosedAt.Time,
	}
}
