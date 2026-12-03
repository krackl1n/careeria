package policy

import (
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

type Limits struct {
	ProfileLinks, Skills, PreferenceItems int
	ResumeMaxBytes                        int64
	ResumeMediaTypes                      []string
	DownloadTTL                           time.Duration
}

func (l Limits) Validate() error {
	if l.ProfileLinks < 1 || l.ProfileLinks > profile.MaxLinks || l.Skills < 1 || l.Skills > skillset.MaxSkills || l.PreferenceItems < 1 || l.PreferenceItems > preferences.MaxItems || l.ResumeMaxBytes < 1 || len(l.ResumeMediaTypes) == 0 || l.DownloadTTL <= 0 {
		return domain.ErrInvalid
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
