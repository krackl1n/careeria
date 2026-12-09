package resumefile

import (
	"time"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

const Purpose = "candidate_resume"

type UploadInstructions struct {
	URL       string
	Method    string
	Headers   map[string]string
	ExpiresAt time.Time
}

type Observation = resumeversion.Observation

type UploadResult struct {
	Observation Observation
	Upload      *UploadInstructions
}

type Download struct {
	URL       string
	ExpiresAt time.Time
}
