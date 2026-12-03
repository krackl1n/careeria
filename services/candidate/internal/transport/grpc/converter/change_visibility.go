package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToChangeVisibilityInput(actor uuid.UUID, req *pb.ChangeVisibilityRequest) (dto.ChangeVisibility, error) {
	var out dto.ChangeVisibility
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, err
	}

	out.Visibility, err = visibility(req.Visibility)
	if err != nil {
		return out, err
	}

	out.Contacts, err = contactVisibility(req.ContactVisibility)
	if err != nil {
		return out, err
	}

	return out, nil
}

func ToChangeVisibilityResponse(result *profile.Profile) *pb.ChangeVisibilityResponse {
	return &pb.ChangeVisibilityResponse{Profile: Profile(result)}
}
