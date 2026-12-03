package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToAddExperienceInput(actor uuid.UUID, req *pb.AddExperienceRequest) (command.AddExperience, error) {
	var out command.AddExperience
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}
	out.RequestID, err = UUID(req.CreateRequestId)
	if err != nil {
		return out, err
	}
	out.Details, err = experienceInput(req.Details)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToAddExperienceResponse(result command.ExperienceResult) *pb.AddExperienceResponse {
	return &pb.AddExperienceResponse{Experience: Experience(result.Experience), ProfileVersion: result.ProfileVersion}
}
