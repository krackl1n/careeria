package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	education "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	profilecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type ProfileAddEducation struct {
	ProfileTarget
	RequestID uuid.UUID
	Details   education.Studies
}

func ToAddEducationInput(actor uuid.UUID, req *pb.AddEducationRequest) (ProfileAddEducation, error) {
	var out ProfileAddEducation
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToAddEducationInput", err)
	}

	out.RequestID, err = UUID(req.CreateRequestId)
	if err != nil {
		return out, apperr.Wrap("converter.ToAddEducationInput", err)
	}

	out.Details, err = educationInput(req.Details)
	if err != nil {
		return out, apperr.Wrap("converter.ToAddEducationInput", err)
	}

	return out, nil
}

func ToAddEducationResponse(result profilecase.EducationResult) *pb.AddEducationResponse {
	return &pb.AddEducationResponse{
		Education:      Education(result.Education),
		ProfileVersion: result.ProfileVersion,
	}
}
