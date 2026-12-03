package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToUpdateEducationInput(actor uuid.UUID, req *pb.UpdateEducationRequest) (command.UpdateEducation, error) {
	var out command.UpdateEducation
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}
	out.ID, err = UUID(req.EducationId)
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Details, err = educationInput(req.Details)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToUpdateEducationResponse(result command.EducationResult) *pb.UpdateEducationResponse {
	return &pb.UpdateEducationResponse{Education: Education(result.Education), ProfileVersion: result.ProfileVersion}
}
