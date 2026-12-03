package policy

import (
	"strings"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

type Limits struct {
	ResumeMaxBytes   int64
	ResumeMediaTypes []string
	DownloadTTL      time.Duration
}

func (l Limits) Validate() error {
	if l.ResumeMaxBytes < 1 || len(l.ResumeMediaTypes) == 0 || l.DownloadTTL <= 0 {
		return domain.ErrInvalid
	}

	seen := make(map[string]bool, len(l.ResumeMediaTypes))
	for _, mediaType := range l.ResumeMediaTypes {
		if strings.TrimSpace(mediaType) != mediaType || !strings.Contains(mediaType, "/") || seen[mediaType] {
			return domain.ErrInvalid
		}

		seen[mediaType] = true
	}

	return nil
}

func (l Limits) AllowsFile(mime string, size int64) bool {
	if size < 1 || size > l.ResumeMaxBytes {
		return false
	}

	for _, v := range l.ResumeMediaTypes {
		if mime == v {
			return true
		}
	}

	return false
}
