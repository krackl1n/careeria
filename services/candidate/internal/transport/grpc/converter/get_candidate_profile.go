package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func ToGetCandidateProfileInput(actor uuid.UUID, req *pb.GetCandidateProfileRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	id, err := UUID(req.CandidateId)
	if err != nil {
		return QueryInput{}, apperr.Wrap("converter.ToGetCandidateProfileInput", err)
	}

	return QueryInput{
		ActorID:    actor,
		ResourceID: id,
	}, nil
}

func ToGetCandidateProfileResponse(result view.Document) *pb.GetCandidateProfileResponse {
	response := &pb.GetCandidateProfileResponse{Profile: Document(result)}
	return response
}
