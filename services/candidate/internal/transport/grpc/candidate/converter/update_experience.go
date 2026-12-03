package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToUpdateExperienceInput(actor uuid.UUID, req *pb.UpdateExperienceRequest) (command.UpdateExperience, error) {
	var out command.UpdateExperience
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}
	out.ID, err = UUID(req.ExperienceId)
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Details, err = experienceInput(req.Details)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToUpdateExperienceResponse(result command.ExperienceResult) *pb.UpdateExperienceResponse {
	return &pb.UpdateExperienceResponse{Experience: Experience(result.Experience), ProfileVersion: result.ProfileVersion}
}
