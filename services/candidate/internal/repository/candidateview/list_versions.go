package candidateview

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresReader) ListVersions(ctx context.Context, resumeID uuid.UUID, limit int, beforeOrdinal *int32) (view.VersionPage, error) {
	if limit < 1 || limit > 100 || (beforeOrdinal != nil && *beforeOrdinal < 1) {
		return view.VersionPage{}, apperr.Wrap("candidateview.ListVersions", domain.ErrInvalid)
	}

	const query = `
SELECT id,
       resume_id,
       ordinal,
       operation_id,
       request_hash,
       file_id,
       status,
       original_filename,
       verified_mime_type,
       verified_size_bytes,
       verified_checksum,
       ready_at,
       VERSION,
       created_at,
       updated_at
FROM public.resume_versions
WHERE resume_id = $1
    AND ($2::integer IS NULL
         OR ordinal < $2)
ORDER BY ordinal DESC
LIMIT $3
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, resumeID, beforeOrdinal, limit+1)
	if err != nil {
		return view.VersionPage{}, repository.Errors.Translate("list resume versions", err)
	}

	defer rows.Close()
	result := view.VersionPage{Versions: []resumeversion.Version{}}
	for rows.Next() {
		var item resumeversion.Version
		var mime pgtype.Text
		var size pgtype.Int8
		var checksum pgtype.Text
		if err := rows.Scan(
			&item.ID,
			&item.ResumeID,
			&item.Ordinal,
			&item.OperationID,
			&item.RequestHash,
			&item.FileID,
			&item.Status,
			&item.OriginalFilename,
			&mime,
			&size,
			&checksum,
			&item.ReadyAt,
			&item.Version,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return view.VersionPage{}, repository.Errors.Translate("scan candidate data", err)
		}

		if len(result.Versions) == limit {
			ordinal := result.Versions[limit-1].Ordinal
			result.NextOrdinal = &ordinal
			break
		}

		if mime.Valid && size.Valid && checksum.Valid {
			item.Verified = &resumeversion.Metadata{
				MIMEType:  mime.String,
				SizeBytes: size.Int64,
				Checksum:  checksum.String,
			}
		}

		result.Versions = append(result.Versions, item)
	}

	return result, repository.Errors.Translate("list resume versions", rows.Err())
}
