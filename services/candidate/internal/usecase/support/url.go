package support

import (
	"net/url"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
)

func URL(raw string, expires, now time.Time) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || !expires.After(now) {
		return domain.ErrDependency
	}
	return nil
}
func UploadURL(u file.UploadInstructions, now time.Time) error {
	if u.Method != "PUT" && u.Method != "POST" {
		return domain.ErrDependency
	}
	return URL(u.URL, u.ExpiresAt, now)
}
