package content

import (
	"errors"
	"strings"
	"testing"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func TestMetadataValidate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		mime    string
		size    int64
		digest  string
		invalid bool
	}{
		{"verified", "application/pdf", 1, strings.Repeat("a", 64), false},
		{"header value with parameters", "application/pdf; charset=utf-8", 1, strings.Repeat("a", 64), true},
		{"noncanonical MIME", "APPLICATION/PDF", 1, strings.Repeat("a", 64), true},
		{"zero bytes", "application/pdf", 0, strings.Repeat("a", 64), true},
		{"ETag is not content digest", "application/pdf", 1, "etag-2", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := (Metadata{MIMEType: tt.mime, SizeBytes: tt.size, SHA256: tt.digest}).Validate()
			if (err != nil) != tt.invalid {
				t.Fatalf("unexpected result %v", err)
			}
			if err != nil && !errors.Is(err, domain.ErrInvalid) {
				t.Fatal("missing domain error")
			}
		})
	}
}
