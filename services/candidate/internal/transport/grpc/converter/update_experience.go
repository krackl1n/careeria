package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	experience "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	profilecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type ProfileUpdateExperience struct {
	ProfileTarget
	ID              uuid.UUID
	ExpectedVersion int64
	Details         experience.Employment
}

func ToUpdateExperienceInput(actor uuid.UUID, req *pb.UpdateExperienceRequest) (ProfileUpdateExperience, error) {
	var out ProfileUpdateExperience
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateExperienceInput", err)
	}

	out.ID, err = UUID(req.ExperienceId)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateExperienceInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.Details, err = experienceInput(req.Details)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateExperienceInput", err)
	}

	return out, nil
}

func ToUpdateExperienceResponse(result profilecase.ExperienceResult) *pb.UpdateExperienceResponse {
	return &pb.UpdateExperienceResponse{
		Experience:     Experience(result.Experience),
		ProfileVersion: result.ProfileVersion,
	}
}
