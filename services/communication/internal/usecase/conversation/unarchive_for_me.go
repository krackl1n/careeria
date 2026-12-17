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

func (s *Service) UnarchiveConversationForMe(ctx context.Context, actorID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.ArchiveConversation); err != nil {
		return nil, apperr.Access("authorize UnarchiveConversationForMe", err)
	}

	var result *conversation.Conversation
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		if _, err := current.RequireRead(actorID); err != nil {
			return apperr.Access("check current participation", err)
		}

		now := s.clock.Now()
		before := current.Version
		changed, err := current.UnarchiveFor(actorID, expected, now)
		if err != nil {
			return apperr.Domain("UnarchiveConversationForMe", err)
		}

		result = current
		if !changed {
			return nil
		}

		if err := s.conversations.Update(tx, current, before); err != nil {
			return fmt.Errorf("save conversation: %w", err)
		}

		e := event.ConversationArchivedForParticipant{
			EventID:        s.ids.New(),
			ConversationID: current.ID,
			IdentityID:     actorID,
			Archived:       false,
			Version:        current.Version,
			OccurredAt:     now,
		}

		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(
				apperr.Internal,
				"communication_event_encoding_failed",
				"could not encode ConversationArchivedForParticipant",
				err,
			)
		}

		if err := s.outbox.Create(
			tx,
			s.ids.New(),
			e.EventID,
			current.ID,
			current.ID,
			"Conversation",
			"ConversationArchivedForParticipant",
			current.Version,
			payload,
			now,
		); err != nil {
			return fmt.Errorf("save ConversationArchivedForParticipant: %w", err)
		}

		result = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("UnarchiveConversationForMe transaction", err)
	}

	return result, nil
}
