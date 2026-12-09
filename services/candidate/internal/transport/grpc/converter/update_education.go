package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	education "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	profilecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type ProfileUpdateEducation struct {
	ProfileTarget
	ID              uuid.UUID
	ExpectedVersion int64
	Details         education.Studies
}

func ToUpdateEducationInput(actor uuid.UUID, req *pb.UpdateEducationRequest) (ProfileUpdateEducation, error) {
	var out ProfileUpdateEducation
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateEducationInput", err)
	}

	out.ID, err = UUID(req.EducationId)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateEducationInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.Details, err = educationInput(req.Details)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdateEducationInput", err)
	}

	return out, nil
}

func ToUpdateEducationResponse(result profilecase.EducationResult) *pb.UpdateEducationResponse {
	return &pb.UpdateEducationResponse{
		Education:      Education(result.Education),
		ProfileVersion: result.ProfileVersion,
	}
}
