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

func (s *Service) AddParticipant(ctx context.Context, actorID, conversationID uuid.UUID, identityID uuid.UUID, expected int64) (*conversation.Conversation, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.AddParticipant); err != nil {
		return nil, apperr.Access("authorize AddParticipant", err)
	}

	if err := s.identities.RequireActive(ctx, []uuid.UUID{identityID}); err != nil {
		return nil, apperr.Dependency("check added identity", err)
	}

	if initial.Type.Contextual() {
		if err := s.contexts.CheckParticipants(ctx, actorID, resource, []uuid.UUID{identityID}); err != nil {
			return nil, apperr.Dependency("check added context participant", err)
		}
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
		if err := current.AddParticipant(actorID, identityID, expected, s.limits, now); err != nil {
			return apperr.Domain("AddParticipant", err)
		}

		if err := s.conversations.Update(tx, current, before); err != nil {
			return fmt.Errorf("save conversation: %w", err)
		}

		p, err := current.Participant(identityID)
		if err != nil {
			return err
		}

		e := event.ParticipantAdded{
			EventID:             s.ids.New(),
			ConversationID:      current.ID,
			IdentityID:          identityID,
			VisibleFromSequence: p.VisibleFromSequence,
			Version:             current.Version,
			OccurredAt:          now,
		}

		payload, err := s.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode ParticipantAdded", err)
		}

		if err := s.outbox.Create(
			tx,
			s.ids.New(),
			e.EventID,
			current.ID,
			current.ID,
			"Conversation",
			"ParticipantAdded",
			current.Version,
			payload,
			now,
		); err != nil {
			return fmt.Errorf("save ParticipantAdded: %w", err)
		}

		result = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("AddParticipant transaction", err)
	}

	return result, nil
}
