package content

import (
	"encoding/hex"
	"fmt"
	"mime"
	"strings"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Metadata struct {
	MIMEType  string
	SizeBytes int64
	SHA256    string
}

func (m Metadata) Validate() error {
	if err := ValidateMIMEType(m.MIMEType); err != nil {
		return err
	}
	if m.SizeBytes <= 0 {
		return fmt.Errorf("%w: verified size must be positive", domain.ErrInvalid)
	}
	return ValidateSHA256(m.SHA256)
}

func ValidateSHA256(value string) error {
	raw, err := hex.DecodeString(value)
	if err != nil || len(raw) != 32 {
		return fmt.Errorf("%w: checksum must be a SHA-256 hex digest", domain.ErrInvalid)
	}
	return nil
}

func ValidateMIMEType(value string) error {
	base, parameters, err := mime.ParseMediaType(value)
	if err != nil || len(parameters) != 0 || base != value || !strings.Contains(base, "/") {
		return fmt.Errorf("%w: verified MIME type must be canonical", domain.ErrInvalid)
	}
	return nil
}
