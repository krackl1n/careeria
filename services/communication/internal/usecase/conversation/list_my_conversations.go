package conversation

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) ListMyConversations(
	ctx context.Context,
	actorID uuid.UUID,
	includeArchived bool,
	limit int,
	cursor *readmodel.ConversationCursor,
) (readmodel.ConversationPage, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return readmodel.ConversationPage{}, apperr.Domain("check actor", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, access.Resource{}, access.ListConversations); err != nil {
		return readmodel.ConversationPage{}, apperr.Dependency("authorize conversation list", err)
	}

	result, err := s.view.ListConversations(ctx, actorID, includeArchived, limit, cursor)
	if err != nil {
		return readmodel.ConversationPage{}, apperr.Dependency("list conversations", err)
	}

	return result, nil
}
