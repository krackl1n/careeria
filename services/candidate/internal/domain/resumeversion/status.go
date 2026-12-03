package resumeversion

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type Status string

const (
	Uploading Status = "UPLOADING"
	Checking  Status = "CHECKING"
	Ready     Status = "READY"
	Rejected  Status = "REJECTED"
	Expired   Status = "EXPIRED"
	Cancelled Status = "CANCELLED"
)

type Metadata struct {
	MIMEType  string
	SizeBytes int64
	Checksum  string
}

func (m Metadata) Validate() error {
	if !value.Text(m.MIMEType, 255) || m.SizeBytes <= 0 || !value.Text(m.Checksum, 256) {
		return domain.ErrInvalid
	}
	return nil
}
