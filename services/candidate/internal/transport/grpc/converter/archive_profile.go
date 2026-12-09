package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func ToArchiveProfileInput(actor uuid.UUID, req *pb.ArchiveProfileRequest) (ProfileTarget, error) {
	var out ProfileTarget
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToArchiveProfileInput", err)
	}

	return out, nil
}

func ToArchiveProfileResponse(result *profile.Profile) *pb.ArchiveProfileResponse {
	return &pb.ArchiveProfileResponse{Profile: Profile(result)}
}
