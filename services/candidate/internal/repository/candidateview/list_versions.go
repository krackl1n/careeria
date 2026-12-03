package candidateview

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

// Version history is for owners only; authorization belongs to the calling use case.
func (r *PostgresReader) ListVersions(ctx context.Context, resumeID uuid.UUID, limit int, beforeOrdinal *int32) (view.VersionPage, error) {
	if limit < 1 || limit > 100 || (beforeOrdinal != nil && *beforeOrdinal < 1) {
		return view.VersionPage{}, domain.ErrInvalid
	}
	rows, err := r.client.Executor(ctx).Query(ctx, `SELECT jsonb_build_object('ID',t.id,'ResumeID',t.resume_id,'Ordinal',t.ordinal,'OperationID',t.operation_id,'RequestHash',t.request_hash,'FileID',t.file_id,'Status',t.status,'OriginalFilename',t.original_filename,'Verified',CASE WHEN t.verified_mime_type IS NULL THEN NULL ELSE jsonb_build_object('MIMEType',t.verified_mime_type,'SizeBytes',t.verified_size_bytes,'Checksum',t.verified_checksum) END,'ReadyAt',t.ready_at,'Version',t.version,'CreatedAt',t.created_at,'UpdatedAt',t.updated_at) FROM public.resume_versions t WHERE t.resume_id=$1 AND ($2::integer IS NULL OR t.ordinal<$2) ORDER BY t.ordinal DESC LIMIT $3`, resumeID, beforeOrdinal, limit+1)
	if err != nil {
		return view.VersionPage{}, err
	}
	defer rows.Close()
	var result view.VersionPage
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return view.VersionPage{}, err
		}
		if len(result.Versions) == limit {
			n := result.Versions[limit-1].Ordinal
			result.NextOrdinal = &n
			break
		}
		var item resumeversion.State
		if err := json.Unmarshal(raw, &item); err != nil {
			return view.VersionPage{}, err
		}
		result.Versions = append(result.Versions, item)
	}
	return result, pgutil.Error("list resume versions", rows.Err())
}
