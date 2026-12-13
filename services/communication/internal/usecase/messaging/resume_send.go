package messaging

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

func (w *SendWorkflow) Resume(ctx context.Context, operationID uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error) {
	op, err := w.operations.GetByID(ctx, operationID)
	if err != nil {
		return nil, readmodel.Message{}, 0, apperr.Dependency("load send operation", err)
	}

	if op.Status == sendoperation.Failed {
		failed, err := w.Compensate(ctx, operationID)
		return failed, readmodel.Message{}, 0, err
	}

	if op.Status == sendoperation.Sent {
		return w.Finalize(ctx, operationID)
	}

	current, err := w.conversations.GetByID(ctx, op.ConversationID)
	if err != nil {
		return op, readmodel.Message{}, 0, apperr.Dependency("load pending conversation", err)
	}

	resource := access.Resource{ConversationID: current.ID, Type: current.Type, ContextID: current.ContextID}
	authorizationErr := w.authorizer.Authorize(ctx, op.SenderID, resource, access.SendMessage)
	if authorizationErr != nil {
		if !errors.Is(authorizationErr, domain.ErrForbidden) && !errors.Is(authorizationErr, domain.ErrNotFound) {
			return op, readmodel.Message{}, current.Version, apperr.Dependency("authorize pending send", authorizationErr)
		}

		failed, err := w.Fail(ctx, operationID, "ACCESS_REVOKED")
		if err != nil {
			return failed, readmodel.Message{}, 0, err
		}

		if failed.Status == sendoperation.Sent {
			return w.Finalize(ctx, operationID)
		}

		failed, err = w.Compensate(ctx, operationID)
		return failed, readmodel.Message{}, current.Version, err
	}

	if op.Status == sendoperation.Preparing {
		receipts := make([]attachment.Binding, 0, len(op.Reservations))
		var bindErr error
		for _, r := range op.Reservations {
			if r.Status != reservation.Pending {
				continue
			}

			a, err := w.files.Bind(ctx, op.SenderID, op.ConversationID, op.MessageID, r)
			if err != nil {
				bindErr = err
				break
			}

			receipts = append(receipts, a)
		}

		if len(receipts) > 0 {
			op, err = w.RecordBindings(ctx, operationID, receipts)
			if err != nil {
				return op, readmodel.Message{}, current.Version, err
			}
		}

		if op.Status == sendoperation.Sent {
			return w.Finalize(ctx, operationID)
		}

		if op.Status == sendoperation.Failed {
			failed, err := w.Compensate(ctx, operationID)
			return failed, readmodel.Message{}, current.Version, err
		}

		if bindErr != nil {
			if !errors.Is(bindErr, domain.ErrInvalid) && !errors.Is(bindErr, domain.ErrForbidden) && !errors.Is(bindErr, domain.ErrNotFound) && !errors.Is(bindErr, domain.ErrState) {
				return op, readmodel.Message{}, current.Version, apperr.Dependency("prepare file binding", bindErr)
			}

			failed, err := w.Fail(ctx, operationID, "FILE_REJECTED")
			if err != nil {
				return failed, readmodel.Message{}, 0, err
			}

			if failed.Status == sendoperation.Sent {
				return w.Finalize(ctx, operationID)
			}

			failed, err = w.Compensate(ctx, operationID)
			return failed, readmodel.Message{}, current.Version, err
		}

		op, err = w.MarkReady(ctx, operationID)
		if err != nil {
			if !errors.Is(err, domain.ErrLimit) && !errors.Is(err, domain.ErrInvalid) {
				return op, readmodel.Message{}, current.Version, err
			}

			failed, err := w.Fail(ctx, operationID, "ATTACHMENT_POLICY_REJECTED")
			if err != nil {
				return failed, readmodel.Message{}, 0, err
			}

			if failed.Status == sendoperation.Sent {
				return w.Finalize(ctx, operationID)
			}

			failed, err = w.Compensate(ctx, operationID)
			return failed, readmodel.Message{}, current.Version, err
		}
	}

	op, view, version, err := w.Finalize(ctx, operationID)
	if err == nil {
		return op, view, version, nil
	}

	if !errors.Is(err, domain.ErrForbidden) && !errors.Is(err, domain.ErrState) && !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, domain.ErrBeforeMembership) && !errors.Is(err, domain.ErrInvalid) && !errors.Is(err, domain.ErrLimit) {
		return op, view, version, err
	}

	failed, failErr := w.Fail(ctx, operationID, "SEND_PRECONDITION_LOST")
	if failErr != nil {
		return failed, readmodel.Message{}, 0, failErr
	}

	if failed.Status == sendoperation.Sent {
		return w.Finalize(ctx, operationID)
	}

	failed, failErr = w.Compensate(ctx, operationID)
	return failed, readmodel.Message{}, version, failErr
}
