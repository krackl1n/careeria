package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func ToRestoreProfileInput(actor uuid.UUID, req *pb.RestoreProfileRequest) (ProfileTarget, error) {
	var out ProfileTarget
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToRestoreProfileInput", err)
	}

	return out, nil
}

func ToRestoreProfileResponse(result *profile.Profile) *pb.RestoreProfileResponse {
	return &pb.RestoreProfileResponse{Profile: Profile(result)}
}
