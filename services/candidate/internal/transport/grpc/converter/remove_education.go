package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToRemoveEducationInput(actor uuid.UUID, req *pb.RemoveEducationRequest) (dto.RemoveEducation, error) {
	var out dto.RemoveEducation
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
	return out, nil
}

func ToRemoveEducationResponse(result int64) *pb.RemoveEducationResponse {
	return &pb.RemoveEducationResponse{ProfileVersion: result}
}
