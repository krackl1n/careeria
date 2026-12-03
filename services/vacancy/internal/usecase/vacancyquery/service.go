package vacancyquery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/readmodel"
)

var ErrInvalidInput = errors.New("invalid query input")

type Repository interface {
	Get(context.Context, uuid.UUID) (*domain.Vacancy, error)
	GetPublished(context.Context, uuid.UUID) (*domain.Vacancy, error)
	ListCompany(context.Context, uuid.UUID, bool, int, *readmodel.Cursor) (readmodel.Page, error)
}

type Service struct{ repository Repository }

func NewService(repo Repository) (*Service, error) {
	if repo == nil {
		return nil, errors.New("vacancy query repository is required")
	}

	return &Service{repository: repo}, nil
}
