package messaging

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"

	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (w *SendWorkflow) Compensate(ctx context.Context, operationID uuid.UUID) (*sendoperation.Operation, error) {
	initial, err := w.operations.GetByID(ctx, operationID)
	if err != nil {
		return nil, apperr.Dependency("load send compensation", err)
	}

	if initial.Status != sendoperation.Failed {
		return initial, apperr.Domain("compensate only failed sends", domain.ErrState)
	}

	released := make(map[int]*attachment.Attachment)
	var failures []error
	for i, r := range initial.Reservations {
		if r.Status == reservation.Released {
			continue
		}

		a, err := w.files.ReleaseReserved(ctx, initial.SenderID, initial.ConversationID, initial.MessageID, r)
		if err != nil {
			failures = append(failures, fmt.Errorf("release reserved file %s: %w", r.FileID, err))
			continue
		}

		released[i] = a
	}

	var result *sendoperation.Operation
	err = w.transactions.Do(ctx, func(tx context.Context) error {
		current, err := w.operations.Lock(tx, operationID)
		if err != nil {
			return err
		}

		result = current
		before := current.Version
		for i, a := range released {
			if a == nil {
				if err := current.ReleaseUnbound(initial.Reservations[i], w.clock.Now()); err != nil {
					return err
				}
				continue
			}
			if _, err := current.ConfirmRelease(*a, w.clock.Now()); err != nil {
				return err
			}
		}

		if current.Version == before {
			return nil
		}

		return w.operations.Update(tx, current, before)
	})
	if err != nil {
		return result, apperr.Dependency("persist send compensation", err)
	}

	if len(failures) > 0 {
		return result, apperr.Dependency("send compensation remains pending", errors.Join(failures...))
	}

	return result, nil
}
