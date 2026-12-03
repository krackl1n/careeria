package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func ToListResumesInput(actor uuid.UUID, req *pb.ListResumesRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}
	id, err := UUID(req.CandidateId)
	if err != nil {
		return QueryInput{}, err
	}
	return pageInput(actor, id, "resumes", req.PageSize, req.PageToken)
}
func ToListResumesResponse(result view.ResumePage, input QueryInput) (*pb.ListResumesResponse, error) {
	token, err := encodePageToken(result.Next, nil, input.Scope)
	if err != nil {
		return nil, err
	}
	response := &pb.ListResumesResponse{NextPageToken: token}
	for _, item := range result.Resumes {
		response.Resumes = append(response.Resumes, ResumeState(item))
	}
	return response, nil
}
