package storage

import (
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Object struct {
	Key       string
	VersionID string
}

func (o Object) RequirePinned(key string) error {
	if o.Key != key || o.Key == "" || o.VersionID == "" {
		return fmt.Errorf("%w: storage returned an unpinned or foreign object", domain.ErrObjectVersion)
	}
	return nil
}

type Multipart struct {
	ObjectKey   string
	UploadID    string
	OperationID uuid.UUID
}

type SignedURL struct {
	URL       string
	ExpiresAt time.Time
}

func (u SignedURL) RequireDeadline(deadline, now time.Time) error {
	parsed, err := url.Parse(u.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || !u.ExpiresAt.After(now) || u.ExpiresAt.After(deadline) {
		return fmt.Errorf("%w: signed URL exceeds persisted grant or is invalid", domain.ErrInvalid)
	}
	return nil
}
