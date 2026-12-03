package event

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type VacancyClosed struct {
	Metadata
	VacancyID uuid.UUID     `json:"vacancy_id"`
	CompanyID uuid.UUID     `json:"company_id"`
	Version   int64         `json:"version"`
	Status    domain.Status `json:"status"`
}

func NewVacancyClosed(metadata Metadata, vacancy *domain.Vacancy) Event {
	return VacancyClosed{
		Metadata:  metadata,
		VacancyID: vacancy.ID,
		CompanyID: vacancy.CompanyID,
		Version:   vacancy.Version,
		Status:    vacancy.Status,
	}
}

func (VacancyClosed) EventType() string { return "vacancy.closed" }

func (e VacancyClosed) AggregateID() uuid.UUID { return e.VacancyID }

func (e VacancyClosed) AggregateVersion() int64 { return e.Version }
