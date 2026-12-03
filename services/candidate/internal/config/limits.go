package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

// Runtime quotas can tighten the versioned API hard limits, never enlarge them.
type Limits struct {
	ProfileLinks, Skills, PreferenceItems int
	ResumeMaxBytes                        int64
	ResumeMediaTypes                      []string
	DownloadTTL                           time.Duration
}

func (l Limits) Validate() error {
	if l.ProfileLinks < 1 || l.ProfileLinks > profile.MaxLinks || l.Skills < 1 || l.Skills > skillset.MaxSkills || l.PreferenceItems < 1 || l.PreferenceItems > preferences.MaxItems {
		return fmt.Errorf("collection limits exceed API bounds or are not positive")
	}
	if l.ResumeMaxBytes <= 0 || len(l.ResumeMediaTypes) == 0 || l.DownloadTTL <= 0 {
		return fmt.Errorf("resume size, MIME types and download TTL are required")
	}
	seen := map[string]bool{}
	for _, v := range l.ResumeMediaTypes {
		if strings.TrimSpace(v) != v || !strings.Contains(v, "/") || seen[v] {
			return fmt.Errorf("invalid or duplicate resume MIME type")
		}
		seen[v] = true
	}
	return nil
}
