package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func ToCreateProfileInput(actor uuid.UUID, req *pb.CreateProfileRequest) (command.CreateProfile, error) {
	var out command.CreateProfile
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.ActorID = actor
	out.RequestID, err = UUID(req.CreateRequestId)
	if err != nil {
		return out, err
	}
	out.Details, err = profileInput(req.Details)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToCreateProfileResponse(result *profile.Profile) *pb.CreateProfileResponse {
	return &pb.CreateProfileResponse{Profile: Profile(result)}
}
