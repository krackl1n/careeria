package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func ToGetResumeInput(actor uuid.UUID, req *pb.GetResumeRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	id, err := UUID(req.ResumeId)
	if err != nil {
		return QueryInput{}, apperr.Wrap("converter.ToGetResumeInput", err)
	}

	return QueryInput{
		ActorID:    actor,
		ResourceID: id,
	}, nil
}

func ToGetResumeResponse(result view.ResumeDocument) *pb.GetResumeResponse {
	response := &pb.GetResumeResponse{Resume: ResumeValue(result.Resume)}
	if result.ActiveVersion != nil {
		response.ActiveVersion = VersionValue(*result.ActiveVersion)
	}

	return response
}
