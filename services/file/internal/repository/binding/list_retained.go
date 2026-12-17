package binding

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) ListRetained(ctx context.Context, service, resourceType string, resourceID uuid.UUID, purpose string, ids []uuid.UUID) ([]readmodel.RetainedFile, error) {
	const query = `
SELECT f.id, b.id, f.owner_identity_id, f.verified_checksum
FROM public.file_bindings b
JOIN public.files f ON f.id = b.file_id
WHERE b.owner_service = $1 AND b.resource_type = $2 AND b.resource_id = $3
  AND f.purpose = $4 AND f.id = ANY($5::uuid[])
  AND b.status = 'ACTIVE' AND f.state = 'READY'
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, service, resourceType, resourceID, purpose, ids)
	if err != nil {
		return nil, repository.Errors.Translate("binding.ListRetained", err)
	}
	defer rows.Close()

	result := make([]readmodel.RetainedFile, 0, len(ids))
	for rows.Next() {
		var item readmodel.RetainedFile
		if err := rows.Scan(&item.FileID, &item.BindingID, &item.OwnerIdentityID, &item.SHA256); err != nil {
			return nil, repository.Errors.Translate("scan retained file", err)
		}
		result = append(result, item)
	}
	return result, repository.Errors.Translate("read retained files", rows.Err())
}
