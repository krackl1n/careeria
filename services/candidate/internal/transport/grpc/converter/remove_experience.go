package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
)

type ProfileRemoveExperience struct {
	ProfileTarget
	ID              uuid.UUID
	ExpectedVersion int64
}

func ToRemoveExperienceInput(actor uuid.UUID, req *pb.RemoveExperienceRequest) (ProfileRemoveExperience, error) {
	var out ProfileRemoveExperience
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToRemoveExperienceInput", err)
	}

	out.ID, err = UUID(req.ExperienceId)
	if err != nil {
		return out, apperr.Wrap("converter.ToRemoveExperienceInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	return out, nil
}

func ToRemoveExperienceResponse(result int64) *pb.RemoveExperienceResponse {
	return &pb.RemoveExperienceResponse{ProfileVersion: result}
}
