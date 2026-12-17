package conversation

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) CreateDirectConversation(ctx context.Context, actorID, requestID, peerID uuid.UUID) (*conversation.Conversation, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, apperr.Domain("check actor", err)
	}

	if requestID == uuid.Nil {
		return nil, apperr.Domain("require creation key", domain.ErrInvalid)
	}

	now := s.clock.Now()
	prototype, err := conversation.NewDirect(s.ids.New(), actorID, peerID, now)
	if err != nil {
		return nil, apperr.Domain("create conversation aggregate", err)
	}

	resource := access.Resource{Type: conversation.Direct, PeerID: peerID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.CreateDirect); err != nil {
		return nil, apperr.Dependency("authorize creation", err)
	}

	if err := s.identities.RequireActive(ctx, prototype.ParticipantIDs()); err != nil {
		return nil, apperr.Dependency("check participant identities", err)
	}

	hash, err := s.hasher.Hash("DIRECT", actorID, peerID)
	if err != nil {
		return nil, apperr.New(apperr.Internal, "communication_hash_failed", "could not hash creation attributes", err)
	}

	var result *conversation.Conversation
	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			id, storedHash, err := s.requests.GetConversation(tx, requestID)
			if err == nil {
				if storedHash != hash {
					return domain.ErrOperationReused
				}

				current, err := s.conversations.Lock(tx, id)
				if err != nil {
					return err
				}

				p, err := current.Participant(actorID)
				if err != nil {
					return apperr.Access("read creation replay", err)
				}

				if err := p.RequireActive(); err != nil {
					return apperr.Access("read creation replay", err)
				}

				result = current
				return nil
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return fmt.Errorf("load creation receipt: %w", err)
			}

			existing, err := s.conversations.GetByPair(tx, *prototype.DirectPair)
			if err == nil {
				current, err := s.conversations.Lock(tx, existing.ID)
				if err != nil {
					return err
				}

				p, err := current.Participant(actorID)
				if err != nil {
					return apperr.Access("read canonical direct", err)
				}

				if err := p.RequireActive(); err != nil {
					return apperr.Access("read canonical direct", err)
				}

				if err := s.requests.Create(tx, requestID, current.ID, hash, now); err != nil {
					return err
				}

				result = current
				return nil
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return fmt.Errorf("find canonical direct: %w", err)
			}

			current := prototype
			if err := s.conversations.Create(tx, current, requestID, hash); err != nil {
				return fmt.Errorf("save conversation: %w", err)
			}

			if err := s.requests.Create(tx, requestID, current.ID, hash, now); err != nil {
				return fmt.Errorf("save creation receipt: %w", err)
			}

			e := event.ConversationCreated{
				EventID:          s.ids.New(),
				ConversationID:   current.ID,
				ConversationType: current.Type,
				ContextID:        current.ContextID,
				ParticipantIDs:   current.ParticipantIDs(),
				Version:          current.Version,
				OccurredAt:       now,
			}

			payload, err := s.encoder.Encode(e)
			if err != nil {
				return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode ConversationCreated", err)
			}

			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				e.EventID,
				current.ID,
				current.ID,
				"Conversation",
				"ConversationCreated",
				current.Version,
				payload,
				now,
			); err != nil {
				return fmt.Errorf("save ConversationCreated: %w", err)
			}

			result = current
			return nil
		})
	})
	if err != nil {
		return nil, apperr.Dependency("create conversation transaction", err)
	}

	return result, nil
}
