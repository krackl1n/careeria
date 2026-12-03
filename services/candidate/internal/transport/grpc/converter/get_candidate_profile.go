package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

func ToGetCandidateProfileInput(actor uuid.UUID, req *pb.GetCandidateProfileRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}

	id, err := UUID(req.CandidateId)
	if err != nil {
		return QueryInput{}, err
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
