package resumepreference

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func cloneState(s State) State { s.PrimaryResumeID = value.Clone(s.PrimaryResumeID); return s }
