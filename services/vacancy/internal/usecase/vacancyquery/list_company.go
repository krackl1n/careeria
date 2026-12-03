package vacancyquery

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/vacancy/internal/dto"
	"github.com/krackl1n/careeria/services/vacancy/internal/readmodel"
)

func (s *Service) ListCompany(ctx context.Context, input dto.ListInput) (readmodel.Page, error) {
	if input.CompanyID == uuid.Nil || (input.View != dto.ViewPublic && input.View != dto.ViewCompany) ||
		input.PageSize < 1 || input.PageSize > 100 {
		return readmodel.Page{}, ErrInvalidInput
	}

	if input.Cursor != nil && (input.Cursor.Time.IsZero() || input.Cursor.ID == uuid.Nil) {
		return readmodel.Page{}, ErrInvalidInput
	}

	page, err := s.repository.ListCompany(ctx, input.CompanyID, input.View == dto.ViewPublic, input.PageSize, input.Cursor)
	if err != nil {
		return readmodel.Page{}, fmt.Errorf("list company vacancies: %w", err)
	}

	return page, nil
}
