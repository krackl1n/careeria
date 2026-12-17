package messaging

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) AddReaction(ctx context.Context, actorID, conversationID, messageID uuid.UUID, code string, expected int64) (*reaction.Reaction, int64, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, 0, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, 0, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.React); err != nil {
		return nil, 0, apperr.Access("authorize React", err)
	}

	var version int64
	var changed bool
	var result *reaction.Reaction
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

		if err := m.RequireContent(); err != nil {
			return err
		}

		if err := current.ExpectVersion(expected); err != nil {
			return err
		}

		now := s.clock.Now()
		result, err = reaction.New(messageID, actorID, code, s.limits, now)
		if err != nil {
			return err
		}

		changed, err = s.reactions.Create(tx, result)
		if err != nil {
			return err
		}

		version = current.Version
		if !changed {
			result, err = s.reactions.Get(tx, messageID, actorID, code)
			return err
		}

		before := current.Version
		if err := current.GuardMessageChange(actorID, expected, now); err != nil {
			return err
		}

		if err := s.conversations.Update(tx, current, before); err != nil {
			return err
		}

		e := event.MessageReactionChanged{
			EventID:             s.ids.New(),
			ConversationID:      conversationID,
			MessageID:           messageID,
			IdentityID:          actorID,
			ConversationVersion: current.Version,
			EmojiCode:           code,
			Added:               true,
			OccurredAt:          now,
		}

		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode MessageReactionChanged", err)
		}

		if err := s.outbox.Create(
			tx,
			s.ids.New(),
			e.EventID,
			conversationID,
			conversationID,
			"Conversation",
			"MessageReactionChanged",
			current.Version,
			payload,
			now,
		); err != nil {
			return fmt.Errorf("save MessageReactionChanged: %w", err)
		}

		version = current.Version
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Dependency("AddReaction transaction", err)
	}

	return result, version, nil
}
