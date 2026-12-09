package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func ToGetMyProfileInput(actor uuid.UUID, req *pb.GetMyProfileRequest) (QueryInput, error) {
	if req == nil {
		return QueryInput{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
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
