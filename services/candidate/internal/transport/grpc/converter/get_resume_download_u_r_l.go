package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
)

func ToGetResumeDownloadURLInput(actor uuid.UUID, req *pb.GetResumeDownloadURLRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	id, err := UUID(req.ResumeVersionId)
	if err != nil {
		return QueryInput{}, apperr.Wrap("converter.ToGetResumeDownloadURLInput", err)
	}

	return QueryInput{
		ActorID:    actor,
		ResourceID: id,
	}, nil
}

func ToGetResumeDownloadURLResponse(result file.Download) *pb.GetResumeDownloadURLResponse {
	response := &pb.GetResumeDownloadURLResponse{
		Url:       result.URL,
		ExpiresAt: stamp(result.ExpiresAt),
	}
	return response
}
