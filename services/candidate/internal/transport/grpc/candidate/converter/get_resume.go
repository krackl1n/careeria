package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func ToGetResumeInput(actor uuid.UUID, req *pb.GetResumeRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}
	id, err := UUID(req.ResumeId)
	if err != nil {
		return QueryInput{}, err
	}
	return QueryInput{ActorID: actor, ResourceID: id}, nil
}
func ToGetResumeResponse(result view.ResumeDocument) *pb.GetResumeResponse {
	response := &pb.GetResumeResponse{Resume: ResumeState(result.Resume)}
	if result.ActiveVersion != nil {
		response.ActiveVersion = VersionState(*result.ActiveVersion)
	}
	return response
}
