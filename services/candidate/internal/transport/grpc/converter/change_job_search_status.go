package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type ProfileChangeSearchStatus struct {
	ProfileTarget
	Status profile.SearchStatus
}

func ToChangeJobSearchStatusInput(actor uuid.UUID, req *pb.ChangeJobSearchStatusRequest) (ProfileChangeSearchStatus, error) {
	var out ProfileChangeSearchStatus
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToChangeJobSearchStatusInput", err)
	}

	out.Status, err = searchStatus(req.SearchStatus)
	if err != nil {
		return out, apperr.Wrap("converter.ToChangeJobSearchStatusInput", err)
	}

	return out, nil
}

func ToChangeJobSearchStatusResponse(result *profile.Profile) *pb.ChangeJobSearchStatusResponse {
	return &pb.ChangeJobSearchStatusResponse{Profile: Profile(result)}
}
