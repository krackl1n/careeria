package candidateview

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type ResumePage struct {
	Resumes []resume.State
	Next    *Cursor
}
type VersionPage struct {
	Versions    []resumeversion.State
	NextOrdinal *int32
}

type ResumeDocument struct {
	Resume        resume.State
	ActiveVersion *resumeversion.State
}
