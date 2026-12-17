package messaging

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/event"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (w *SendWorkflow) Finalize(ctx context.Context, operationID uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error) {
	initial, err := w.operations.GetByID(ctx, operationID)
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.Dependency("load send finalization", err)
	}

	c, err := w.conversations.GetByID(ctx, initial.ConversationID)
	if err != nil {
		return initial, readmodel.Message{}, 0, apperr.Dependency("load final conversation", err)
	}

	action := access.SendMessage
	if initial.Status == sendoperation.Sent {
		action = access.ReadConversation
	}

	if err := w.authorizer.Authorize(ctx, initial.SenderID, access.Resource{ConversationID: c.ID, Type: c.Type, ContextID: c.ContextID}, action); err != nil {
		return initial, readmodel.Message{}, c.Version, apperr.Access("authorize send finalization", err)
	}

	var result *sendoperation.Operation
	var view readmodel.Message
	var version, observedVersion int64
	err = w.transactions.Do(ctx, func(tx context.Context) error {
		current, err := w.conversations.Lock(tx, initial.ConversationID)
		if err != nil {
			return err
		}

		op, err := w.operations.Lock(tx, operationID)
		if err != nil {
			return err
		}

		result = op
		version = current.Version
		observedVersion = current.Version
		p, err := current.RequireRead(op.SenderID)
		if err != nil {
			return apperr.Access("check final participation", err)
		}

		if op.Status == sendoperation.Sent {
			view, err = w.view.GetMessage(tx, current.ID, op.SenderID, op.MessageID)
			return err
		}

		if op.Status == sendoperation.Failed {
			return nil
		}

		if op.Status != sendoperation.Ready {
			return domain.ErrAttachmentsPending
		}

		if err := current.RequireWrite(op.SenderID); err != nil {
			return err
		}

		var reply *message.Reference
		if op.ReplyToMessageID != uuid.Nil {
			target, err := w.messages.GetByID(tx, op.ReplyToMessageID)
			if err != nil {
				return err
			}

			if target.ConversationID != current.ID {
				return apperr.Access("check final reply scope", domain.ErrNotFound)
			}

			if err := p.RequireSequence(target.Sequence); err != nil {
				return apperr.Access("check final reply visibility", err)
			}

			reference := target.Reference()
			reply = &reference
		}

		now := w.clock.Now()
		beforeConversation, beforeOperation := current.Version, op.Version
		sequence, err := current.AllocateSequence(op.SenderID, beforeConversation, now)
		if err != nil {
			return err
		}

		files, err := op.ConfirmedAttachments()
		if err != nil {
			return err
		}

		m, err := message.New(op.MessageID, current.ID, op.SenderID, sequence, op.Content, reply, files, w.limits, now)
		if err != nil {
			return err
		}

		if err := w.conversations.Update(tx, current, beforeConversation); err != nil {
			return fmt.Errorf("persist allocated sequence: %w", err)
		}

		if err := w.messages.Create(tx, m, op.ID); err != nil {
			return fmt.Errorf("persist sent message: %w", err)
		}

		if err := op.Commit(m, now); err != nil {
			return err
		}

		if err := w.operations.Update(tx, op, beforeOperation); err != nil {
			return fmt.Errorf("commit send intent: %w", err)
		}

		receipt, err := w.receipts.Get(tx, current.ID, op.SenderID)
		if errors.Is(err, domain.ErrNotFound) {
			receipt, err = readreceipt.New(current.ID, op.SenderID, now)
		}

		if err != nil {
			return err
		}

		if _, err := receipt.Advance(m.Reference(), p.VisibleFromSequence, now); err != nil {
			return err
		}

		if _, err := w.receipts.Save(tx, receipt); err != nil {
			return fmt.Errorf("advance sender watermark: %w", err)
		}

		e := event.MessageSent{
			EventID:        w.ids.New(),
			ConversationID: current.ID,
			MessageID:      m.ID,
			SenderID:       m.SenderID,
			Sequence:       m.Sequence,
			Version:        m.Version,
			OccurredAt:     now,
		}

		payload, err := w.encoder.Encode(e)
		if err != nil {
			return apperr.New(apperr.Internal, "communication_event_encoding_failed", "could not encode MessageSent", err)
		}

		if err := w.outbox.Create(tx, w.ids.New(), e.EventID, m.ID, current.ID, "Message", "MessageSent", m.Version, payload, now); err != nil {
			return fmt.Errorf("persist MessageSent: %w", err)
		}

		view, err = w.view.GetMessage(tx, current.ID, op.SenderID, m.ID)
		version = current.Version
		return err
	})
	if err != nil {
		return nil, readmodel.Message{}, observedVersion, apperr.Dependency("finalize send transaction", err)
	}

	return result, view, version, nil
}
