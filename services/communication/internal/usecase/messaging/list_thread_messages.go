package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) ListThreadMessages(ctx context.Context, actorID, conversationID uuid.UUID, rootID uuid.UUID, after int64, limit int) (readmodel.ThreadPage, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return readmodel.ThreadPage{}, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return readmodel.ThreadPage{}, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.ReadConversation); err != nil {
		return readmodel.ThreadPage{}, apperr.Access("authorize ReadConversation", err)
	}

	var result readmodel.ThreadPage
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		if _, err := current.RequireRead(actorID); err != nil {
			return apperr.Access("check read participation", err)
		}

		result, err = s.view.ListThread(tx, conversationID, actorID, rootID, after, limit)
		return err
	})
	if err != nil {
		return readmodel.ThreadPage{}, apperr.Dependency("ListThreadMessages transaction", err)
	}

	return result, nil
}
