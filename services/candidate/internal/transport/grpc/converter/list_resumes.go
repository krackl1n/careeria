package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func ToListResumesInput(actor uuid.UUID, req *pb.ListResumesRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	id, err := UUID(req.CandidateId)
	if err != nil {
		return QueryInput{}, apperr.Wrap("converter.ToListResumesInput", err)
	}

	return pageInput(actor, id, "resumes", req.PageSize, req.PageToken)
}

func ToListResumesResponse(result view.ResumePage, input QueryInput) (*pb.ListResumesResponse, error) {
	token, err := encodePageToken(result.Next, nil, input.Scope)
	if err != nil {
		return nil, apperr.Wrap("converter.ToListResumesResponse", err)
	}

	response := &pb.ListResumesResponse{NextPageToken: token}
	for _, item := range result.Resumes {
		response.Resumes = append(response.Resumes, ResumeValue(item))
	}

	return response, nil
}
