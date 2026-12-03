package event

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type VacancyPublished struct {
	Metadata
	VacancyID uuid.UUID     `json:"vacancy_id"`
	CompanyID uuid.UUID     `json:"company_id"`
	Version   int64         `json:"version"`
	Status    domain.Status `json:"status"`
}

func NewVacancyPublished(metadata Metadata, vacancy *domain.Vacancy) Event {
	return VacancyPublished{
		Metadata:  metadata,
		VacancyID: vacancy.ID,
		CompanyID: vacancy.CompanyID,
		Version:   vacancy.Version,
		Status:    vacancy.Status,
	}
}

func (VacancyPublished) EventType() string { return "vacancy.published" }

func (e VacancyPublished) AggregateID() uuid.UUID { return e.VacancyID }

func (e VacancyPublished) AggregateVersion() int64 { return e.Version }
