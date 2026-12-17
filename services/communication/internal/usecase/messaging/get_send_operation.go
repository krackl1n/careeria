package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) GetSendOperation(ctx context.Context, actorID, conversationID, operationID uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, readmodel.Message{}, 0, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.ReadConversation); err != nil {
		return nil, readmodel.Message{}, 0, apperr.Access("authorize ReadConversation", err)
	}

	var op *sendoperation.Operation
	var view readmodel.Message
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		if _, err := current.RequireRead(actorID); err != nil {
			return apperr.Access("check operation participation", err)
		}

		op, err = s.operations.GetByID(tx, operationID)
		if err != nil {
			return err
		}

		if err := op.RequireOwner(actorID, conversationID); err != nil {
			return apperr.Access("check operation owner", err)
		}

		version = current.Version
		if op.Status == sendoperation.Sent {
			view, err = s.view.GetMessage(tx, conversationID, actorID, op.MessageID)
			return err
		}

		return nil
	})
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.Dependency("read send operation transaction", err)
	}

	return op, view, version, nil
}
