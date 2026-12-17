package conversation

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) GetConversation(ctx context.Context, actorID, conversationID uuid.UUID) (*conversation.Conversation, *readreceipt.ReadReceipt, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, nil, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, nil, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.ReadConversation); err != nil {
		return nil, nil, apperr.Access("authorize read conversation", err)
	}

	var result *conversation.Conversation
	var receipt *readreceipt.ReadReceipt
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		if _, err := current.RequireRead(actorID); err != nil {
			return apperr.Access("check current participation", err)
		}

		receipt, err = s.receipts.Get(tx, conversationID, actorID)
		if errors.Is(err, domain.ErrNotFound) {
			receipt, err = readreceipt.New(conversationID, actorID, s.clock.Now())
		}

		if err != nil {
			return err
		}

		result = current
		return nil
	})
	if err != nil {
		return nil, nil, apperr.Dependency("read conversation transaction", err)
	}

	return result, receipt, nil
}
