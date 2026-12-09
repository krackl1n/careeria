package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func ToListDiscoverableCandidatesInput(actor uuid.UUID, req *pb.ListDiscoverableCandidatesRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	id := uuid.Nil
	return pageInput(actor, id, "candidates", req.PageSize, req.PageToken)
}

func ToListDiscoverableCandidatesResponse(result view.Page, input QueryInput) (*pb.ListDiscoverableCandidatesResponse, error) {
	token, err := encodePageToken(result.Next, nil, input.Scope)
	if err != nil {
		return nil, apperr.Wrap("converter.ToListDiscoverableCandidatesResponse", err)
	}

	response := &pb.ListDiscoverableCandidatesResponse{NextPageToken: token}
	for _, item := range result.Candidates {
		response.Candidates = append(response.Candidates, Card(item))
	}

	return response, nil
}
