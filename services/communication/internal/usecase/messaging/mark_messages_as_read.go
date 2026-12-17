package messaging

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) MarkMessagesAsRead(ctx context.Context, actorID, conversationID, messageID uuid.UUID, expected int64) (*readreceipt.ReadReceipt, int64, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, 0, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, 0, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.MarkRead); err != nil {
		return nil, 0, apperr.Access("authorize MarkRead", err)
	}

	var result *readreceipt.ReadReceipt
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

		if err := current.ExpectVersion(expected); err != nil {
			return err
		}

		now := s.clock.Now()
		receipt, err := s.receipts.Get(tx, conversationID, actorID)
		if errors.Is(err, domain.ErrNotFound) {
			receipt, err = readreceipt.New(conversationID, actorID, now)
		}

		if err != nil {
			return err
		}

		changed, err := receipt.Advance(m.Reference(), p.VisibleFromSequence, now)
		if err != nil {
			return err
		}

		result = receipt
		version = current.Version
		if !changed {
			return nil
		}

		before := current.Version
		if err := current.GuardInteraction(actorID, expected, now); err != nil {
			return err
		}

		if err := s.conversations.Update(tx, current, before); err != nil {
			return err
		}

		changed, err = s.receipts.Save(tx, receipt)
		if err != nil {
			return err
		}

		version = current.Version
		if !changed {
			result, err = s.receipts.Get(tx, conversationID, actorID)
			return err
		}

		e := event.MessagesRead{
			EventID:          s.ids.New(),
			ConversationID:   conversationID,
			IdentityID:       actorID,
			LastReadSequence: receipt.LastReadSequence,
			OccurredAt:       now,
		}

		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode MessagesRead", err)
		}

		if err := s.outbox.Create(
			tx,
			s.ids.New(),
			e.EventID,
			conversationID,
			conversationID,
			"Conversation",
			"MessagesRead",
			current.Version,
			payload,
			now,
		); err != nil {
			return fmt.Errorf("save MessagesRead: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, 0, apperr.Dependency("mark read transaction", err)
	}

	return result, version, nil
}
