package messaging

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) DeleteMessage(
	ctx context.Context,
	actorID, conversationID, messageID uuid.UUID,
	expectedConversation, expectedMessage int64,
) (readmodel.Message, int64, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return readmodel.Message{}, 0, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return readmodel.Message{}, 0, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.DeleteMessage); err != nil {
		return readmodel.Message{}, 0, apperr.Access("authorize DeleteMessage", err)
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
		if err := current.ExpectVersion(expectedConversation); err != nil {
			return err
		}

		detached, err := m.SoftDelete(actorID, expectedMessage, now)
		if err != nil {
			return apperr.Domain("soft delete message", err)
		}

		result = readmodel.Message{Message: m}
		version = current.Version
		if m.Version == beforeMessage {
			result, err = s.view.GetMessage(tx, conversationID, actorID, messageID)
			return err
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

		jobs := make([]*attachmentcleanup.Job, 0, len(detached))
		for _, a := range detached {
			j, err := attachmentcleanup.New(
				s.ids.New(),
				m.ID,
				a.FileID,
				a.BindingID,
				a.BindOperationID,
				a.ReleaseOperationID,
				"MESSAGE_DELETED",
				now,
				now,
			)
			if err != nil {
				return err
			}

			jobs = append(jobs, j)
		}

		if err := s.jobs.CreateMany(tx, jobs); err != nil {
			return err
		}

		e := event.MessageDeleted{
			EventID:        s.ids.New(),
			ConversationID: conversationID,
			MessageID:      m.ID,
			Sequence:       m.Sequence,
			Version:        m.Version,
			OccurredAt:     now,
		}

		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode MessageDeleted", err)
		}

		if err := s.outbox.Create(tx, s.ids.New(), e.EventID, m.ID, conversationID, "Message", "MessageDeleted", m.Version, payload, now); err != nil {
			return fmt.Errorf("save MessageDeleted: %w", err)
		}

		result, err = s.view.GetMessage(tx, conversationID, actorID, messageID)
		version = current.Version
		return err
	})
	if err != nil {
		return readmodel.Message{}, 0, apperr.Dependency("DeleteMessage transaction", err)
	}

	return result, version, nil
}
