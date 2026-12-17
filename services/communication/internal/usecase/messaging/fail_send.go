package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (w *SendWorkflow) Fail(ctx context.Context, operationID uuid.UUID, code string) (*sendoperation.Operation, error) {
	initial, err := w.operations.GetByID(ctx, operationID)
	if err != nil {
		return nil, apperr.Dependency("load failed send", err)
	}

	var result *sendoperation.Operation
	err = w.transactions.Do(ctx, func(tx context.Context) error {
		if _, err := w.conversations.Lock(tx, initial.ConversationID); err != nil {
			return err
		}

		current, err := w.operations.Lock(tx, operationID)
		if err != nil {
			return err
		}

		result = current
		if current.Status == sendoperation.Sent || current.Status == sendoperation.Failed {
			return nil
		}

		before := current.Version
		if err := current.Fail(code, w.clock.Now()); err != nil {
			return err
		}

		return w.operations.Update(tx, current, before)
	})
	if err != nil {
		return result, apperr.Dependency("fail send transaction", err)
	}

	return result, nil
}
