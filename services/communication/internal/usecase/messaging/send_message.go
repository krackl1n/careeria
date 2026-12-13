package messaging

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (s *Service) SendMessage(
	ctx context.Context,
	actorID, conversationID, operationID uuid.UUID,
	expected int64,
	content string,
	fileIDs []uuid.UUID,
	replyID uuid.UUID,
) (*sendoperation.Operation, readmodel.Message, int64, error) {
	if err := access.RequireIdentity(actorID); err != nil {
		return nil, readmodel.Message{}, 0, apperr.Domain("check actor", err)
	}

	initial, err := s.conversations.GetByID(ctx, conversationID)
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.Dependency("load conversation", err)
	}

	resource := access.Resource{ConversationID: initial.ID, Type: initial.Type, ContextID: initial.ContextID}
	if err := s.authorizer.Authorize(ctx, actorID, resource, access.SendMessage); err != nil {
		return nil, readmodel.Message{}, 0, apperr.Access("authorize SendMessage", err)
	}

	if operationID == uuid.Nil {
		return nil, readmodel.Message{}, 0, apperr.Domain("require send operation key", domain.ErrInvalid)
	}

	hash, err := s.hasher.HashSend(actorID, conversationID, content, fileIDs, replyID)
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.New(apperr.Internal, "communication_hash_failed", "could not hash send attributes", err)
	}

	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			current, err := s.conversations.Lock(tx, conversationID)
			if err != nil {
				return err
			}

			p, err := current.RequireRead(actorID)
			if err != nil {
				return apperr.Access("check current participation", err)
			}

			existing, err := s.operations.GetByID(tx, operationID)
			if err == nil {
				if err := existing.RequireOwner(actorID, conversationID); err != nil {
					return apperr.Access("check send operation owner", err)
				}

				return existing.Match(actorID, conversationID, hash)
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return err
			}

			if err := current.RequireWrite(actorID); err != nil {
				return err
			}

			if err := current.ExpectVersion(expected); err != nil {
				return err
			}

			if replyID != uuid.Nil {
				reply, err := s.messages.GetByID(tx, replyID)
				if err != nil {
					return err
				}

				if reply.ConversationID != conversationID {
					return apperr.Access("check reply scope", domain.ErrNotFound)
				}

				if err := p.RequireSequence(reply.Sequence); err != nil {
					return apperr.Access("check reply visibility", err)
				}
			}

			files := make([]reservation.Reservation, 0, len(fileIDs))
			for _, id := range fileIDs {
				r, err := reservation.New(s.ids.New(), id, s.ids.New(), s.ids.New())
				if err != nil {
					return err
				}

				files = append(files, r)
			}

			op, err := sendoperation.New(operationID, conversationID, actorID, s.ids.New(), hash, content, replyID, files, s.limits, s.clock.Now())
			if err != nil {
				return apperr.Domain("prepare send operation", err)
			}

			return s.operations.Create(tx, op)
		})
	})
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.Dependency("prepare send transaction", err)
	}

	return s.processor.Resume(ctx, operationID)
}
