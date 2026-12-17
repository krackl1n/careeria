package messaging

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) EditMessage(
	ctx context.Context,
	actorID, conversationID, messageID uuid.UUID,
	expectedConversation, expectedMessage int64,
	content string,
) (readmodel.Message, int64, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return readmodel.Message{}, 0, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return readmodel.Message{}, 0, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.EditMessage); err != nil {
		return readmodel.Message{}, 0, apperr.Access("authorize EditMessage", err)
	}

	var result readmodel.Message
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.conversations.Lock(tx, conversationID)
		if err != nil {
			return err
		}

		p, err := current.RequireRead(actorID)
		if err != nil {
			return apperr.Access("check current participation", err)
		}

		if err := current.RequireWrite(actorID); err != nil {
			return err
		}

		m, err := s.messages.Lock(tx, messageID)
		if err != nil {
			return err
		}

		if m.ConversationID != conversationID {
			return apperr.Access("check message scope", domain.ErrNotFound)
		}

		if err := p.RequireSequence(m.Sequence); err != nil {
			return apperr.Access("check message visibility", err)
		}

		now := s.clock.Now()
		beforeConversation, beforeMessage := current.Version, m.Version
		if err := m.Edit(actorID, expectedMessage, content, s.limits, now); err != nil {
			return apperr.Domain("edit message", err)
		}

		if err := current.GuardMessageChange(actorID, expectedConversation, now); err != nil {
			return err
		}

		if err := s.conversations.Update(tx, current, beforeConversation); err != nil {
			return err
		}

		if err := s.messages.Update(tx, m, beforeMessage); err != nil {
			return err
		}

		e := event.MessageEdited{
			EventID:        s.ids.New(),
			ConversationID: conversationID,
			MessageID:      m.ID,
			Sequence:       m.Sequence,
			Version:        m.Version,
			OccurredAt:     now,
		}

		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode MessageEdited", err)
		}

		if err := s.outbox.Create(tx, s.ids.New(), e.EventID, m.ID, conversationID, "Message", "MessageEdited", m.Version, payload, now); err != nil {
			return fmt.Errorf("save MessageEdited: %w", err)
		}

		result, err = s.view.GetMessage(tx, conversationID, actorID, messageID)
		version = current.Version
		return err
	})
	if err != nil {
		return readmodel.Message{}, 0, apperr.Dependency("EditMessage transaction", err)
	}

	return result, version, nil
}
