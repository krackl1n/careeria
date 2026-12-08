package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type ProfileCreateProfile struct {
	ActorID   uuid.UUID
	RequestID uuid.UUID
	Details   profile.Presentation
}

func ToCreateProfileInput(actor uuid.UUID, req *pb.CreateProfileRequest) (ProfileCreateProfile, error) {
	var out ProfileCreateProfile
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ActorID = actor
	out.RequestID, err = UUID(req.CreateRequestId)
	if err != nil {
		return out, apperr.Wrap("converter.ToCreateProfileInput", err)
	}

	out.Details, err = profileInput(req.Details)
	if err != nil {
		return out, apperr.Wrap("converter.ToCreateProfileInput", err)
	}

	return out, nil
}

func ToCreateProfileResponse(result *profile.Profile) *pb.CreateProfileResponse {
	return &pb.CreateProfileResponse{Profile: Profile(result)}
}
