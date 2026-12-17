package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) ListMessages(ctx context.Context, actorID, conversationID uuid.UUID, before, after int64, limit int) (readmodel.MessagePage, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return readmodel.MessagePage{}, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return readmodel.MessagePage{}, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.ReadConversation); err != nil {
		return readmodel.MessagePage{}, apperr.Access("authorize ReadConversation", err)
	}

	var result readmodel.MessagePage
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		p, err := current.RequireRead(actorID)
		if err != nil {
			return apperr.Access("check read participation", err)
		}

		result, err = s.view.ListMessages(tx, conversationID, actorID, before, after, limit)
		result.VisibleFromSequence = p.VisibleFromSequence
		return err
	})
	if err != nil {
		return readmodel.MessagePage{}, apperr.Dependency("ListMessages transaction", err)
	}

	return result, nil
}
