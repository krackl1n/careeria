package vacancyquery

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
)

func (s *Service) ListCompany(ctx context.Context, companyID uuid.UUID, view View, pageSize int, cursor *readmodel.Cursor) (readmodel.Page, error) {
	if (companyID == uuid.Nil && view != ViewPublic) || (view != ViewPublic && view != ViewCompany) || pageSize <
		1 || pageSize > 100 {
		return readmodel.Page{}, apperr.Wrap("vacancyquery.ListCompany", ErrInvalidInput)
	}

	if cursor != nil && (cursor.Time.IsZero() || cursor.ID == uuid.Nil) {
		return readmodel.Page{}, apperr.Wrap("vacancyquery.ListCompany", ErrInvalidInput)
	}

	page, err := s.repository.ListCompany(ctx, companyID, view == ViewPublic, pageSize, cursor)
	if err != nil {
		return readmodel.Page{}, fmt.Errorf("list company vacancies: %w", err)
	}

	return page, nil
}
