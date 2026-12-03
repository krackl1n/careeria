package event

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type VacancyArchived struct {
	Metadata
	VacancyID uuid.UUID     `json:"vacancy_id"`
	CompanyID uuid.UUID     `json:"company_id"`
	Version   int64         `json:"version"`
	Status    domain.Status `json:"status"`
}

func NewVacancyArchived(metadata Metadata, vacancy *domain.Vacancy) Event {
	return VacancyArchived{
		Metadata:  metadata,
		VacancyID: vacancy.ID,
		CompanyID: vacancy.CompanyID,
		Version:   vacancy.Version,
		Status:    vacancy.Status,
	}
}

func (VacancyArchived) EventType() string { return "vacancy.archived" }

func (e VacancyArchived) AggregateID() uuid.UUID { return e.VacancyID }

func (e VacancyArchived) AggregateVersion() int64 { return e.Version }
