package event

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type VacancyDraftCreated struct {
	Metadata
	VacancyID uuid.UUID     `json:"vacancy_id"`
	CompanyID uuid.UUID     `json:"company_id"`
	Version   int64         `json:"version"`
	Status    domain.Status `json:"status"`
}

func NewVacancyDraftCreated(metadata Metadata, vacancy *domain.Vacancy) Event {
	return VacancyDraftCreated{
		Metadata:  metadata,
		VacancyID: vacancy.ID,
		CompanyID: vacancy.CompanyID,
		Version:   vacancy.Version,
		Status:    vacancy.Status,
	}
}

func (VacancyDraftCreated) EventType() string { return "vacancy.draft_created" }

func (e VacancyDraftCreated) AggregateID() uuid.UUID { return e.VacancyID }

func (e VacancyDraftCreated) AggregateVersion() int64 { return e.Version }
