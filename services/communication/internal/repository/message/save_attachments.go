package message

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) saveChildren(ctx context.Context, e *domain.Message) error {
	const remove = `
DELETE
FROM public.message_attachments
WHERE message_id = $1
`
	if _, err := r.client.Executor(ctx).Exec(ctx, remove, e.ID); err != nil {
		return repository.Errors.Translate("message.removeAttachments", err)
	}

	const query = `
INSERT INTO public.message_attachments (
 id,message_id,file_id,binding_id,bind_operation_id,release_operation_id,file_name,size_bytes,mime_type,created_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
`
	batch := &pgx.Batch{}
	for _, a := range e.Attachments {
		if a.MessageID != e.ID {
			return fmt.Errorf("message attachment scope: %w", repository.ErrInvalid)
		}

		batch.Queue(
			query,
			a.ID,
			e.ID,
			a.FileID,
			a.BindingID,
			a.BindOperationID,
			a.ReleaseOperationID,
			a.FileName,
			a.SizeBytes,
			a.MIMEType,
			a.CreatedAt,
		)
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range e.Attachments {
		if _, err := results.Exec(); err != nil {
			return repository.Errors.Translate("message.saveAttachments", err)
		}
	}

	return repository.Errors.Translate("message.saveAttachments", results.Close())
}
