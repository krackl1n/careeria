package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToAddEducationInput(actor uuid.UUID, req *pb.AddEducationRequest) (dto.AddEducation, error) {
	var out dto.AddEducation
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

	out.Details, err = educationInput(req.Details)
	if err != nil {
		return out, err
	}

	return out, nil
}

func ToAddEducationResponse(result dto.EducationResult) *pb.AddEducationResponse {
	return &pb.AddEducationResponse{
		Education:      Education(result.Education),
		ProfileVersion: result.ProfileVersion,
	}
}
