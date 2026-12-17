package conversation

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) CloseConversationToReadOnly(ctx context.Context, actorID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.CloseConversation); err != nil {
		return nil, apperr.Access("authorize CloseConversationToReadOnly", err)
	}

	var result *conversation.Conversation
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		now := s.clock.Now()
		before := current.Version
		changed, err := current.CloseToReadOnly(expected, now)
		if err != nil {
			return apperr.Domain("CloseConversationToReadOnly", err)
		}

		result = current
		if !changed {
			return nil
		}

		if err := s.conversations.Update(tx, current, before); err != nil {
			return fmt.Errorf("save conversation: %w", err)
		}

		e := event.ConversationReadOnly{EventID: s.ids.New(), ConversationID: current.ID, Version: current.Version, OccurredAt: now}
		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode ConversationReadOnly", err)
		}

		if err := s.outbox.Create(
			tx,
			s.ids.New(),
			e.EventID,
			current.ID,
			current.ID,
			"Conversation",
			"ConversationReadOnly",
			current.Version,
			payload,
			now,
		); err != nil {
			return fmt.Errorf("save ConversationReadOnly: %w", err)
		}

		result = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("CloseConversationToReadOnly transaction", err)
	}

	return result, nil
}
