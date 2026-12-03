package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

func ToGetMyProfileInput(actor uuid.UUID, req *pb.GetMyProfileRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, domain.ErrInvalid
	}

	id := uuid.Nil
	return QueryInput{
		ActorID:    actor,
		ResourceID: id,
	}, nil
}

func ToGetMyProfileResponse(result view.OwnProfile) *pb.GetMyProfileResponse {
	response := &pb.GetMyProfileResponse{Profile: OwnProfile(result)}
	return response
}
