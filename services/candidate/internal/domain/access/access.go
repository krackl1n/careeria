package access

import "github.com/google/uuid"

type Permission string

const (
	Search         Permission = "search_candidates"
	ViewProfile    Permission = "view_candidate_profile"
	ViewResume     Permission = "view_candidate_resume"
	DownloadResume Permission = "download_candidate_resume"
)

type Request struct {
	ActorID, CandidateID, ResumeVersionID uuid.UUID
	Permission                            Permission
}
