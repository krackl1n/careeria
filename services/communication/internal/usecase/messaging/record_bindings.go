package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (w *SendWorkflow) RecordBindings(ctx context.Context, operationID uuid.UUID, receipts []attachment.Binding) (*sendoperation.Operation, error) {
	var result *sendoperation.Operation
	err := w.transactions.Do(ctx, func(tx context.Context) error {
		current, err := w.operations.Lock(tx, operationID)
		if err != nil {
			return err
		}

		result = current
		if current.Status == sendoperation.Sent {
			return nil
		}

		before := current.Version
		for _, receipt := range receipts {
			a := receipt.Attachment
			if _, err := current.RecordBinding(a, w.clock.Now()); err != nil {
				return apperr.New(
					apperr.Internal,
					"communication_file_receipt_invalid",
					"file binding receipt did not match durable reservation",
					err,
				)
			}

			if err := receipt.RequireFor(current.SenderID, w.limits); err != nil && current.Status != sendoperation.Failed {
				if err := current.Fail("FILE_SCOPE_REJECTED", w.clock.Now()); err != nil {
					return err
				}
			}
		}

		if current.Version == before {
			return nil
		}

		return w.operations.Update(tx, current, before)
	})
	if err != nil {
		return result, apperr.Dependency("record file receipts transaction", err)
	}

	return result, nil
}
