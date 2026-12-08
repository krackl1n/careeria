package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	experience "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	profilecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type ProfileAddExperience struct {
	ProfileTarget
	RequestID uuid.UUID
	Details   experience.Employment
}

func ToAddExperienceInput(actor uuid.UUID, req *pb.AddExperienceRequest) (ProfileAddExperience, error) {
	var out ProfileAddExperience
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToAddExperienceInput", err)
	}

	out.RequestID, err = UUID(req.CreateRequestId)
	if err != nil {
		return out, apperr.Wrap("converter.ToAddExperienceInput", err)
	}

	out.Details, err = experienceInput(req.Details)
	if err != nil {
		return out, apperr.Wrap("converter.ToAddExperienceInput", err)
	}

	return out, nil
}

func ToAddExperienceResponse(result profilecase.ExperienceResult) *pb.AddExperienceResponse {
	return &pb.AddExperienceResponse{
		Experience:     Experience(result.Experience),
		ProfileVersion: result.ProfileVersion,
	}
}
