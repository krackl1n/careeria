package attachment

import (
	"fmt"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"net/url"
	"time"
)

type Download struct {
	URL       string
	ExpiresAt time.Time
}

func (d Download) Validate(now time.Time) error {
	parsed, err := url.Parse(d.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || !d.ExpiresAt.After(now) {
		return fmt.Errorf("%w: a current absolute download URL is required", domain.ErrInvalid)
	}
	return nil
}
