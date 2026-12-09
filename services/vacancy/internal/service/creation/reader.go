package creation

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type Index interface {
	Get(context.Context, uuid.UUID) (uuid.UUID, string, error)
}

type Vacancies interface {
	Get(context.Context, uuid.UUID) (*domain.Vacancy, error)
}

type Reader struct {
	Index     Index
	Vacancies Vacancies
}

func (r Reader) Get(ctx context.Context, key uuid.UUID) (*domain.Vacancy, string, error) {
	id, hash, err := r.Index.Get(ctx, key)
	if err != nil {
		return nil, "", fmt.Errorf("find vacancy creation: %w", err)
	}
	entity, err := r.Vacancies.Get(ctx, id)
	if err != nil {
		return nil, "", fmt.Errorf("load vacancy creation: %w", err)
	}
	return entity, hash, nil
}
