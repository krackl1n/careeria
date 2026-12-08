package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type ProfileUpdateProfile struct {
	ProfileTarget
	Fields []profile.PresentationField
	Values profile.Presentation
}

func ToUpdateProfileInput(actor uuid.UUID, req *pb.UpdateProfileRequest) (ProfileUpdateProfile, error) {
	var out ProfileUpdateProfile
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateProfileInput", err)
	}

	out.Fields, out.Values = profilePatch(req)

	return out, nil
}

func ToUpdateProfileResponse(result *profile.Profile) *pb.UpdateProfileResponse {
	return &pb.UpdateProfileResponse{Profile: Profile(result)}
}
