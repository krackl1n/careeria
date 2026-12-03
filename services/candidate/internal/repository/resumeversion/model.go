package resumeversion

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type row struct {
	State    domain.State
	MIME     *string
	Size     *int64
	Checksum *string
}

const columns = `t.id,t.resume_id,t.ordinal,t.operation_id,t.request_hash,t.file_id,t.status,t.original_filename,t.verified_mime_type,t.verified_size_bytes,t.verified_checksum,t.ready_at,t.version,t.created_at,t.updated_at`
