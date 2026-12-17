package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (w *SendWorkflow) MarkReady(ctx context.Context, operationID uuid.UUID) (*sendoperation.Operation, error) {
	var result *sendoperation.Operation
	err := w.transactions.Do(ctx, func(tx context.Context) error {
		current, err := w.operations.Lock(tx, operationID)
		if err != nil {
			return err
		}

		result = current
		if current.Status != sendoperation.Preparing {
			return nil
		}

		before := current.Version
		if err := current.MarkReady(w.limits, w.clock.Now()); err != nil {
			return apperr.Domain("check prepared attachments", err)
		}

		return w.operations.Update(tx, current, before)
	})
	if err != nil {
		return result, apperr.Dependency("mark send ready transaction", err)
	}

	return result, nil
}
