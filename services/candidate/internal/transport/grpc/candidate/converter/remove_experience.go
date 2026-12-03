package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToRemoveExperienceInput(actor uuid.UUID, req *pb.RemoveExperienceRequest) (command.RemoveExperience, error) {
	var out command.RemoveExperience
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
	return out, nil
}
func ToRemoveExperienceResponse(result int64) *pb.RemoveExperienceResponse {
	return &pb.RemoveExperienceResponse{ProfileVersion: result}
}
