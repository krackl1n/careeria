package event

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type VacancyUpdated struct {
	Metadata
	VacancyID uuid.UUID     `json:"vacancy_id"`
	CompanyID uuid.UUID     `json:"company_id"`
	Version   int64         `json:"version"`
	Status    domain.Status `json:"status"`
}

func NewVacancyUpdated(metadata Metadata, vacancy *domain.Vacancy) Event {
	return VacancyUpdated{
		Metadata:  metadata,
		VacancyID: vacancy.ID,
		CompanyID: vacancy.CompanyID,
		Version:   vacancy.Version,
		Status:    vacancy.Status,
	}
}

func (VacancyUpdated) EventType() string { return "vacancy.updated" }

func (e VacancyUpdated) AggregateID() uuid.UUID { return e.VacancyID }

func (e VacancyUpdated) AggregateVersion() int64 { return e.Version }
