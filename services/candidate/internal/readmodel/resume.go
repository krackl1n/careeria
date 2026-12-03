package candidateview

import (
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type ResumePage struct {
	Resumes []resume.Resume
	Next    *Cursor
}

type VersionPage struct {
	Versions    []resumeversion.Version
	NextOrdinal *int32
}

type ResumeDocument struct {
	Resume        resume.Resume
	ActiveVersion *resumeversion.Version
}
