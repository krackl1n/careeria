package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

func ToGetResumeInput(actor uuid.UUID, req *pb.GetResumeRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}

	id, err := UUID(req.ResumeId)
	if err != nil {
		return QueryInput{}, err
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
