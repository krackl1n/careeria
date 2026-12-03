package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToUpdateProfileInput(actor uuid.UUID, req *pb.UpdateProfileRequest) (dto.UpdateProfile, error) {
	var out dto.UpdateProfile
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, err
	}

	out.Patch, err = profilePatch(req)
	if err != nil {
		return out, err
	}

	return out, nil
}

func ToUpdateProfileResponse(result *profile.Profile) *pb.UpdateProfileResponse {
	return &pb.UpdateProfileResponse{Profile: Profile(result)}
}
