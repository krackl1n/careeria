package resumeversion

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func toDomain(m row) (*domain.Version, error) {
	s := m.State
	if m.MIME != nil && m.Size != nil && m.Checksum != nil {
		s.Verified = &domain.Metadata{MIMEType: *m.MIME, SizeBytes: *m.Size, Checksum: *m.Checksum}
	}
	return domain.FromState(s)
}
