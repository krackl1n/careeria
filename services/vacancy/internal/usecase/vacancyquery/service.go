package vacancyquery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

var ErrInvalidInput = apperr.New(apperr.TypeInvalidArgument, "vacancy_query_invalid_input", "invalid vacancy query", nil)

type Repository interface {
	Get(context.Context, uuid.UUID) (*domain.Vacancy, error)
	GetPublished(context.Context, uuid.UUID) (*domain.Vacancy, error)
	ListCompany(context.Context, uuid.UUID, bool, int, *readmodel.Cursor) (readmodel.Page, error)
}

type Service struct{ repository Repository }

func NewService(repo Repository) (*Service, error) {
	if repo == nil {
		return nil, apperr.New(apperr.TypeInternal, "vacancy_query_repository_required", "vacancy query repository is required", nil)
	}

	return &Service{repository: repo}, nil
}
