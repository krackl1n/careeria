package resumeversion

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func values(s domain.Version) ([]any, error) {
	var mime, checksum *string
	var size *int64
	if s.Verified != nil {
		mime = &s.Verified.MIMEType
		size = &s.Verified.SizeBytes
		checksum = &s.Verified.Checksum
	}

	return []any{s.ID, s.ResumeID, s.Ordinal, s.OperationID, s.RequestHash, s.FileID, s.Status, s.OriginalFilename, mime, size, checksum, s.ReadyAt, s.Version, s.CreatedAt, s.UpdatedAt}, nil
}
