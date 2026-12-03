package converter

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

type PageScope struct {
	ActorID    uuid.UUID
	ResourceID uuid.UUID
	Kind       string
}

type QueryInput struct {
	ActorID       uuid.UUID
	ResourceID    uuid.UUID
	Limit         int
	Cursor        *view.Cursor
	BeforeOrdinal *int32
	Scope         PageScope
}

func pageInput(actor, resource uuid.UUID, kind string, size int32, token string) (QueryInput, error) {
	if size < 0 || size > 100 {
		return QueryInput{}, domain.ErrInvalid
	}

	limit := int(size)
	if limit == 0 {
		limit = 20
	}

	scope := PageScope{
		ActorID:    actor,
		ResourceID: resource,
		Kind:       kind,
	}
	cursor, ordinal, err := decodePageToken(token, scope)
	if err != nil {
		return QueryInput{}, err
	}

	return QueryInput{
		ActorID:       actor,
		ResourceID:    resource,
		Limit:         limit,
		Cursor:        cursor,
		BeforeOrdinal: ordinal,
		Scope:         scope,
	}, nil
}
