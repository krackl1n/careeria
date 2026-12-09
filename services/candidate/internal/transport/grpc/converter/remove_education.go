package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
)

type ProfileRemoveEducation struct {
	ProfileTarget
	ID              uuid.UUID
	ExpectedVersion int64
}

func ToRemoveEducationInput(actor uuid.UUID, req *pb.RemoveEducationRequest) (ProfileRemoveEducation, error) {
	var out ProfileRemoveEducation
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToRemoveEducationInput", err)
	}

	out.ID, err = UUID(req.EducationId)
	if err != nil {
		return out, apperr.Wrap("converter.ToRemoveEducationInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	return out, nil
}

func ToRemoveEducationResponse(result int64) *pb.RemoveEducationResponse {
	return &pb.RemoveEducationResponse{ProfileVersion: result}
}
