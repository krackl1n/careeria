package readmodel

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type Cursor struct {
	Time time.Time
	ID   uuid.UUID
}

type Page struct {
	Vacancies []*domain.Vacancy
	Next      *Cursor
}
