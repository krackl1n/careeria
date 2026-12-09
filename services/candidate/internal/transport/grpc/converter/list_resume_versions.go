package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func ToListResumeVersionsInput(actor uuid.UUID, req *pb.ListResumeVersionsRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	id, err := UUID(req.ResumeId)
	if err != nil {
		return QueryInput{}, apperr.Wrap("converter.ToListResumeVersionsInput", err)
	}

	return pageInput(actor, id, "versions", req.PageSize, req.PageToken)
}

func ToListResumeVersionsResponse(result view.VersionPage, input QueryInput) (*pb.ListResumeVersionsResponse, error) {
	token, err := encodePageToken(nil, result.NextOrdinal, input.Scope)
	if err != nil {
		return nil, apperr.Wrap("converter.ToListResumeVersionsResponse", err)
	}

	response := &pb.ListResumeVersionsResponse{NextPageToken: token}
	for _, item := range result.Versions {
		response.ResumeVersions = append(response.ResumeVersions, VersionValue(item))
	}

	return response, nil
}
