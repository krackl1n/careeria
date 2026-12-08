package event

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type VacancyArchived struct {
	EventID    uuid.UUID     `json:"event_id"`
	OccurredAt time.Time     `json:"occurred_at"`
	VacancyID  uuid.UUID     `json:"vacancy_id"`
	CompanyID  uuid.UUID     `json:"company_id"`
	Version    int64         `json:"version"`
	Status     domain.Status `json:"status"`
}

type VacancyPublished struct {
	EventID    uuid.UUID     `json:"event_id"`
	OccurredAt time.Time     `json:"occurred_at"`
	VacancyID  uuid.UUID     `json:"vacancy_id"`
	CompanyID  uuid.UUID     `json:"company_id"`
	Version    int64         `json:"version"`
	Status     domain.Status `json:"status"`
}

type VacancyUpdated struct {
	EventID    uuid.UUID     `json:"event_id"`
	OccurredAt time.Time     `json:"occurred_at"`
	VacancyID  uuid.UUID     `json:"vacancy_id"`
	CompanyID  uuid.UUID     `json:"company_id"`
	Version    int64         `json:"version"`
	Status     domain.Status `json:"status"`
}

type VacancyDraftCreated struct {
	EventID    uuid.UUID     `json:"event_id"`
	OccurredAt time.Time     `json:"occurred_at"`
	VacancyID  uuid.UUID     `json:"vacancy_id"`
	CompanyID  uuid.UUID     `json:"company_id"`
	Version    int64         `json:"version"`
	Status     domain.Status `json:"status"`
}

type VacancyRestored struct {
	EventID    uuid.UUID     `json:"event_id"`
	OccurredAt time.Time     `json:"occurred_at"`
	VacancyID  uuid.UUID     `json:"vacancy_id"`
	CompanyID  uuid.UUID     `json:"company_id"`
	Version    int64         `json:"version"`
	Status     domain.Status `json:"status"`
}

type VacancyClosed struct {
	EventID    uuid.UUID     `json:"event_id"`
	OccurredAt time.Time     `json:"occurred_at"`
	VacancyID  uuid.UUID     `json:"vacancy_id"`
	CompanyID  uuid.UUID     `json:"company_id"`
	Version    int64         `json:"version"`
	Status     domain.Status `json:"status"`
}
