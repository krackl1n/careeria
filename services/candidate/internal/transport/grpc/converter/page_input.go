package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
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
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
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
		return QueryInput{}, apperr.Wrap("converter.pageInput", err)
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
