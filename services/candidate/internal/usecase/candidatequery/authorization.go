package candidatequery

import (
	"context"

	"github.com/google/uuid"
)

type Permission string

const (
	Search         Permission = "search_candidates"
	ViewProfile    Permission = "view_candidate_profile"
	ViewResume     Permission = "view_candidate_resume"
	DownloadResume Permission = "download_candidate_resume"
)

type Request struct {
	ActorID         uuid.UUID
	CandidateID     uuid.UUID
	ResumeVersionID uuid.UUID
	Permission      Permission
}

type Authorizer interface {
	Check(context.Context, Request) (bool, error)
}
