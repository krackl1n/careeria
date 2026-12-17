package sendoperation

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) saveChildren(ctx context.Context, e *domain.Operation) error {
	const remove = `
DELETE
FROM public.send_operation_reservations
WHERE operation_id = $1
`
	if _, err := r.client.Executor(ctx).Exec(ctx, remove, e.ID); err != nil {
		return repository.Errors.Translate("sendoperation.removeReservations", err)
	}

	const query = `
INSERT INTO public.send_operation_reservations (
 operation_id,position,attachment_id,file_id,bind_operation_id,release_operation_id,status,binding_id,file_name,size_bytes,mime_type,confirmed_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
`
	batch := &pgx.Batch{}
	for i, v := range e.Reservations {
		var binding *uuid.UUID
		var name, mime *string
		var size *int64
		var at *time.Time
		if a := v.Confirmed; a != nil {
			if a.ID != v.AttachmentID || a.MessageID != e.MessageID || a.FileID != v.FileID || a.BindOperationID != v.BindOperationID || a.ReleaseOperationID != v.ReleaseOperationID {
				return fmt.Errorf("sendoperation reservation scope: %w", repository.ErrInvalid)
			}

			binding = &a.BindingID
			name = &a.FileName
			mime = &a.MIMEType
			size = &a.SizeBytes
			at = &a.CreatedAt
		}

		batch.Queue(
			query,
			e.ID,
			i,
			v.AttachmentID,
			v.FileID,
			v.BindOperationID,
			v.ReleaseOperationID,
			string(v.Status),
			binding,
			name,
			size,
			mime,
			at,
		)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range e.Reservations {
		if _, err := results.Exec(); err != nil {
			return repository.Errors.Translate("sendoperation.saveReservations", err)
		}
	}

	return repository.Errors.Translate("sendoperation.saveReservations", results.Close())
}
