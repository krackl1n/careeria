package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type ProfileChangeVisibility struct {
	ProfileTarget
	Visibility profile.Visibility
	Contacts   profile.ContactVisibility
}

func ToChangeVisibilityInput(actor uuid.UUID, req *pb.ChangeVisibilityRequest) (ProfileChangeVisibility, error) {
	var out ProfileChangeVisibility
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToChangeVisibilityInput", err)
	}

	out.Visibility, err = visibility(req.Visibility)
	if err != nil {
		return out, apperr.Wrap("converter.ToChangeVisibilityInput", err)
	}

	out.Contacts, err = contactVisibility(req.ContactVisibility)
	if err != nil {
		return out, apperr.Wrap("converter.ToChangeVisibilityInput", err)
	}

	return out, nil
}

func ToChangeVisibilityResponse(result *profile.Profile) *pb.ChangeVisibilityResponse {
	return &pb.ChangeVisibilityResponse{Profile: Profile(result)}
}
