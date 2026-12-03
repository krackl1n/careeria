package candidate

import (
	"errors"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/ports/service"
)

type Handler struct {
	pb.UnimplementedCandidateProfileServiceServer
	pb.UnimplementedCandidateQueryServiceServer
	pb.UnimplementedResumeServiceServer
	profiles service.CandidateProfile
	resumes  service.Resume
	queries  service.CandidateQuery
}

func NewHandler(profiles service.CandidateProfile, resumes service.Resume, queries service.CandidateQuery) (*Handler, error) {
	if profiles == nil || resumes == nil || queries == nil {
		return nil, errors.New("candidate handler services are required")
	}
	return &Handler{profiles: profiles, resumes: resumes, queries: queries}, nil
}

var _ pb.CandidateProfileServiceServer = (*Handler)(nil)
var _ pb.CandidateQueryServiceServer = (*Handler)(nil)
var _ pb.ResumeServiceServer = (*Handler)(nil)
