package content

import (
	"fmt"
	"mime"
	"strings"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Declaration struct {
	MIMEType  string
	SizeBytes *int64
	SHA256    string
}

func (d Declaration) Validate() error {
	if d.MIMEType != "" {
		base, _, err := mime.ParseMediaType(d.MIMEType)
		if err != nil || !strings.Contains(base, "/") {
			return fmt.Errorf("%w: declared MIME type is invalid", domain.ErrInvalid)
		}
	}
	if d.SizeBytes != nil && *d.SizeBytes <= 0 {
		return fmt.Errorf("%w: declared size must be positive", domain.ErrInvalid)
	}
	if d.SHA256 != "" {
		return ValidateSHA256(d.SHA256)
	}
	return nil
}

func (d Declaration) RequireMatches(actual Metadata) error {
	if err := d.Validate(); err != nil {
		return err
	}
	if d.SizeBytes != nil && *d.SizeBytes != actual.SizeBytes {
		return fmt.Errorf("%w: actual size differs from declared size", domain.ErrContentRejected)
	}
	if d.SHA256 != "" && !strings.EqualFold(d.SHA256, actual.SHA256) {
		return fmt.Errorf("%w: checksum differs from the declared digest", domain.ErrContentRejected)
	}
	return nil
}
